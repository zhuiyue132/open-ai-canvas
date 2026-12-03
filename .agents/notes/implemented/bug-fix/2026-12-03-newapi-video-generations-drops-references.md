# Agent Note: New API 视频通道把参考素材静默丢弃

Status: implemented

## Problem

画布上的「视频复刻」在 `newapi-video-generations-v1` 通道（示例渠道 `CHANNEL_000002`，
基址 `https://api.fatfishtoken.com/v1`）跑出一条与原视频、参考图、画幅全部无关的成片：
源片是 720×1280 竖屏舞台跳舞，产物是 1280×720 横屏窗边人物，且带了本该关掉的音轨。

排查结论是**宿主把字段写成了上游读不懂的名字，上游不报错地丢了它们**。链条：

1. 画布侧完全正常。复刻节点的上游请求体里 `video_urls`、`image_urls`、`aspect_ratio: "9:16"`、
   `resolution: "720p"`、`generate_audio: false`、`seconds: "14"` 都在，媒体 URL 也可公读。
2. 上游是 New API。`POST /v1/video/generations` 的解码结构是固定的 `TaskSubmitReq`：
   `prompt / model / mode / image / images / size / duration / seconds / input_reference / metadata`。
   Go 的 `encoding/json` 默认丢弃未知字段且不返回错误，于是 `image_urls`、`video_urls`、
   `aspect_ratio`、`resolution`、`generate_audio` 全部消失，只剩 `model`、`prompt`、`seconds`。
3. 厂商适配器把 `metadata` 反序列化进自己的请求体（豆包 task 适配器为此暴露
   `content / ratio / resolution / generate_audio / watermark`），再拼 `content[]` 发给方舟。
   模板没写 `metadata`，所以方舟最终只收到
   `{"model": …, "content": [{"type": "text", "text": <提示词>}], "duration": 14}`。

每个观测症状都能对上：`seconds` 是唯一被解码的生成参数，所以时长正好 14 秒；画幅回落默认
16:9；`generate_audio` 未下发所以默认开音轨；参考视频与参考图从未到达模型，而提示词全是
「按 @视频1 重拍、机位对齐、动作接续」这类没有原片就无从执行的元指令，模型只能自由发挥。

## Decision

`newapi-video-generations-v1` 的 `create.body` 只保留 New API 真正解码的三个顶层字段，
媒体与生成参数一律放进 `metadata`：

```json
{
  "model": {"$ref": "request.model"},
  "prompt": {"$ref": "request.prompt"},
  "seconds": {"$toString": {"$ref": "request.duration"}},
  "metadata": {
    "content": {"$omitEmpty": {"$concatArrays": [image_url…, video_url…, audio_url…]}},
    "ratio": {"$coalesce": [{"$ref": "request.aspectRatio"}, "16:9"]},
    "resolution": {"$omitEmpty": {"$ref": "request.resolution"}},
    "generate_audio": {"$ref": "request.generateAudio"}
  }
}
```

`metadata.content` 的元素按素材类别带 `role` 缺省值（`reference_image` / `reference_video` /
`reference_audio`），`media.role` 显式给出时优先。插件版本 `2.0.1` → `2.0.2`。

`metadata.content` 里**不写 text 项**：豆包适配器会先剔除 `type == "text"` 的块再追加
`req.Prompt`，顶层 `prompt` 才是提示词的唯一真相源。写进去只会制造第二份可能漂移的副本。

配套改动两处：

- `videoReferences.layout` 由 `image-urls` 改为新增的 `metadata-content` 读取器
  （`backend/internal/protocol/video_references.go`）。参考图编号按图片在 `metadata.content`
  中的位次计算，首尾帧同样占位，与 `image-urls` 原先按数组位次编号的行为一致。
  短剧的参考图绑定靠这个读取器把「参考图N」映射回媒体 ID，不跟着改会让短剧链路报
  「视频协议未发送本段原提示词」。
- 该读取器把提示词槽位指到顶层 `prompt`，不是 `metadata.content[].text`。理由同上：
  上游最终使用的是 `req.Prompt`。

插件包内的 `docs/interface.md` 同步了字段映射表，并新增「为什么参考素材只能走 metadata」一节，
写明该端点的解码结构以及「改模板前先核对 `TaskSubmitReq`」的约束。

## Alternatives considered

- **改用 `images` 顶层字段（New API 认这个）** — 参考图能通，但 `TaskSubmitReq` 没有任何视频字段，
  参考视频永远到不了上游，复刻的核心输入仍然丢失。只解决一半。
- **换用仓库里现成的 `volcengine-ark-seedance` 插件，走方舟原生 `/api/v3/contents/generations/tasks`**
  — 协议最贴合，`content[]` + `reference_video` role 天然正确。否决理由：`api.fatfishtoken.com`
  只暴露 New API 的网关入口，方舟原生端点不在其上；这条路要换渠道而不是修协议。
- **另建一个 `newapi-seedance-content` 插件，不动 `newapi-video-generations-v1`** — 隔离风险最小。
  否决理由：老插件在本就丢弃全部媒体的情况下并不存在「可保留的既有行为」，另建一份等于把同一条
  线协议的知识分裂成两个维护点；修在原地才能让文档、读取器、模板三者只有一个真相源。
- **顺手把画布提示词里的 `@图片1` / `@视频1` 改写成协议的 `参考图{n}`** — 曾判断画布链路缺少
  token 重写。**核查后否决**：`backend/builtin/curated/packages/seedance-reference-director/SKILL.md`
  记录的 Seedance 2.0 官方引用语法就是 `@图片1` / `@视频1` / `@音频1`，画布发出的正是这个形状；
  改成 `参考图1` 反而会让模型对不上编号。画布链路不做重写是正确行为，不是缺陷。
- **在渠道上手改参数绕过** — 例如把画幅塞进 `size`。`size` 是 `"1280x720"` 语义，塞 `"9:16"`
  会让 Sora 系适配器报非法尺寸；且 `metadata.ratio` 才是豆包适配器读取的字段。不是真正的绕法。

## Consequences

- **收益**：参考图、参考视频、参考音频、画幅、分辨率、音频开关真正到达模型；复刻这类
  强依赖原片的生成从「纯文生视频」恢复成参考驱动。短剧链路的参考图编号规则跟着落到真实
  wire 位置上，比原先指向一个上游会丢弃的 `image_urls` 更准确。
- **代价与已知上限**：
  - 插件版本必须跳到 `2.0.2`。官方插件的启动引导会用镜像内的包覆盖 `/data` 里的 registry，
    同版本不同包摘要会以 `CodeConflict`「该版本的请求插件已安装，但包摘要不同」让后端启动失败，
    所以改模板必须同时改 `version`。
  - 内置插件不能被管理后台上传覆盖（`checkBuiltInPluginReplacement` 直接拒绝），修复只能随镜像发布。
  - `metadata` 这层是 New API 的厂商扩展位，不同适配器暴露的键不同。本模板只覆盖豆包 task 适配器；
    同一网关若接非豆包视频模型，媒体仍可能被丢弃，届时需要独立插件而不是继续往这个包里塞。
  - `watermark` 参数仍未下发：该适配器支持它，但本次修复聚焦媒体丢失，未扩大范围。
- **验证**：`go test ./internal/protocol/ ./internal/app/` 全绿，含新增回归用例
  `TestNewAPIVideoGenerationsCarriesMediaInMetadata`（锁定顶层不得出现 `image_urls` /
  `video_urls` / `aspect_ratio` / `resolution` / `generate_audio`，并逐字段核对
  `metadata.content` 的 type、role、url 与绑定编号）；既有的
  `TestProviderDramaReferenceOfficialPayloads`、`TestProviderDramaReferenceActualOrderAndMultiDigitReplacement`、
  `TestNewAPIChannel2PluginSendsAllReferenceImages`、`TestNewAPIChannel2PluginSendsDeclaredResolution`、
  `TestRunNewAPIChannel2VideoTaskDownloadsTemporaryResult` 等把 wire 断言迁到新形状后仍通过。
  真实渠道上的端到端确认（产物画幅回到 720×1280、内容跟随原片）留待重新部署后手工验收。
