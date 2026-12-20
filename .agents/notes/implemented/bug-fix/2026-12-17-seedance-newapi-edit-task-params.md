# Agent Note: Seedance NewAPI 中转视频编辑任务被上游拒绝参数

Status: implemented

## Problem

画布用 Seedance 2.5（渠道模型 `CHANNEL_000002 / doubao-seedance-2-5-260628`，协议
`newapi-channel-2`）对 21 秒 16:9 参考视频提交「原样输出参考视频，只加打斗音效」，
任务创建成功但随后失败：

```text
The parameters `ratio` and `duration` specified in the request are not valid.
Seedance identified your task as video editing based on your prompt.
Issues: [0] `ratio` must be `adaptive`. [1] `duration` must be `-1`.
```

Seedance 2.5 会按提示词语义自动把任务判为 `video editing`；编辑类型的输出画幅和时长必须
跟随被编辑的输入视频，方舟只接受 `ratio=adaptive`、`duration=-1`。而本通道固定下发
`16:9` 与 `21`：

1. 渠道模型能力配置的 `video.ratios` 不含 `adaptive`，时长范围也没有 `-1` 语义。
2. `newapi-video-generations-v1` 插件直接把 `request.aspectRatio` / `request.duration`
   写进 `metadata.ratio` 与顶层 `seconds`，没有任务类型概念。
3. 约束是不改 NewAPI 服务端代码，也不改用内置 `volcengine-ark-seedance-25` 官方协议。
   NewAPI 的 `TaskSubmitReq` 和豆包适配器 `requestPayload` 虽不认
   `omni_reference_task_type`（会被丢弃），但会把 `metadata.ratio` 和
   `metadata.duration` 透传给方舟；顶层 `seconds > 0` 会覆盖 `metadata.duration`。

## Decision

保留现有 NewAPI 通道，在宿主和声明式插件内完成参数适配：

- 画布视频设置（仅 `newapi-channel-2` 且 Seedance 模型）新增「Seedance 任务」：自动 /
  视频编辑 / 视频续写，写入节点 `metadata.videoTaskType`。
- `buildVideoGenerationMetadata` 把非 `auto` 的 `videoTaskType` 映射为
  `metadata.providerOptions["newapi-channel-2"].omni_reference_task_type`；重试与重新生成
  沿用节点字段重新生成同样映射。
- 插件 `newapi-video-generations-v1` 升到 `2.0.3`，在请求模板中本地读取该 providerOption：
  - `edit`：顶层 `seconds` 置 `"0"`（避免 NewAPI 覆盖），`metadata.ratio` 固定
    `adaptive`，`metadata.duration` 固定 `-1`；
  - `extend`：`metadata.ratio` 固定 `adaptive`，时长沿用用户选择；
  - `auto` / `reference` / 缺省：保持原有 `metadata.ratio` 与 `seconds` 下发。
- 不把 `omni_reference_task_type` 放进插件写往上游的请求体；NewAPI 会丢弃它，上游靠提示词
  自动识别 Seedance 编辑任务，只需要参数值正确。
- `plugin-packages/generate-catalog.mjs` 同步更新该插件规格，避免下次生成目录时回退修复。

## Alternatives considered

- **修改 NewAPI 豆包适配器转发 `omni_reference_task_type`** — 能显式指定任务类型，但违反
  「不改 NewAPI 代码」的约束，还要同时发布上游网关；本次不需要该字段也能通过方舟校验。
- **改用内置 `volcengine-ark-seedance-25` 官方插件直连方舟** — 该插件已支持
  `omni_reference_task_type=edit` 自动固定 `adaptive/-1`，但违反「不走内置火山官方插件」
  的约束，且现有网关地址只暴露 NewAPI 入口，需要新增凭据与渠道。
- **对所有带参考视频的 Seedance 请求一律下发 `adaptive/-1`** — 改动最小、无需 UI，但会
  静默覆盖用户为参考生成选择的画幅与时长，连带影响按秒计价和预期成片，否决。
- **按提示词关键词自动判编辑模式** — 方舟的分类由模型判断，关键词规则不可靠且会随提示词
  变化误伤，改为用户显式选择任务类型。

## Consequences

- **收益**：不改 NewAPI、不换官方插件即可让种子舞式视频编辑提示词通过方舟校验；
  `auto` / `reference` 行为完全保留，用户可按需选择编辑或续写。
- **代价与约束**：
  - 插件版本升到 `2.0.3`；部署后需在渠道模型绑定处把 `doubao-seedance-2-5-260628`
    （以及同协议其他需要编辑能力的 Seedance 模型）的 `protocolRelease` 指向新发行摘要
    `cf4b696eadf900a77f8a71d24bb6a26374c81424987a6ed92c42cc806adcd0ed`，否则旧模型仍锁定
    旧版插件。
  - Web 需要重新构建才能看到任务类型选择；任务输入与重试兼容旧节点（缺省即 `auto`）。
  - 上游仍按提示词自动识别任务类型；若用户在 `edit` 模式下写非编辑提示词，方舟会按参考生成
    处理并跟随原视频画幅/时长，这是该模式的预期语义。
- **验证**：`go test ./internal/protocol` 全量通过（含新增
  `TestNewAPIVideoGenerationsSeedanceTaskType` 覆盖 auto/edit/extend/reference）；
  `go test ./internal/app` 相关用例通过（新增
  `TestProtocolRequestCarriesVideoTaskTypeOptions`）；`web` 下 `bun run typecheck`、
  `bun run typecheck:test` 与 `test/canvas-video-reference-mode.test.ts` 等专项测试通过。
