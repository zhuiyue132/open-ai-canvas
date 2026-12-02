# Agent Note: main v1.9.0 合入 work，按类别结算 216 个冲突并重建品牌产物

Status: implemented

## Problem

`work` 基线为 `a00c9423`（上次同步合入 v1.8.4.1），本批 `origin/main` 与 `upstream/main` 同为 `05e4426a`（`VERSION` = `v1.9.0`）：20 个尚未进入 work 的上游提交，三方合并结果相对 work 基线改动约 4470 个文件（+228874 / −255134）。这批上游本身是一次产品收缩与重整，冲突因此不再集中在文案上：

1. **上游退役整个内置技能库**。`backend/builtin/` 下 1121 个旧中文技能包（相声手艺、对白工坊、发布片三件套等）被删除，改为 `backend/builtin/curated/` 的 GitHub 子目录精选包（`laoli-*`、`zen-drama-*`、`commerce-*` 等）加 `manifest.json` / `covers.json` 策展清单；只有 `影策短剧制作工作流/` 保留。work 在这 105 个文件上只有品牌替换，因此全部是 `UD` 冲突。
2. **品牌面扩大**。上游新增了灵感内容包（`web/scripts/inspiration-credits.txt` → `web/bootstrap/inspiration-content-v1.zip` + 锁文件）、内置技能策展清单、官方素材与 MCP 页面、请求协议管理页面，全部带旧品牌文案；40 个插件包（含 1 个 `author: Yingce / 万有引力`）随上游升级重写了内嵌文档与产物。
3. **测试与夹具的严格类型门禁**。上游测试不进生产 `tsc`，合并带进 140 个测试类型错误，其中最大的一类是 `spyOn(http, "get")` 这类泛型方法 mock 在 `bun:test` 下无法把回调参数与返回值对上。
4. **工具链与文档边界**。`backend/go.mod` 上游把 `x/text` 写成 indirect `v0.40.0`，work 已把它提成直接依赖 `v0.42.0`；根 README、`docs/index.md`、`.gitignore`/`.dockerignore`、`quality.yml` 两侧都有各自的改动。

同步前的固定检查照旧执行：`main` 仍是上游纯镜像（`merge-base --is-ancestor origin/main upstream/main`），上游 `Publish container images` 仍为 `disabled_manually`，本地 `work` 与 `origin/work` 一致。

## Decision

1. **同步只走 merge**：`work` 合并 `upstream/main`，不 rebase、不强推、不额外发 tag；冲突按 [冲突结算规范](./2026-10-28-upstream-conflict-resolution-policy.md) 的类别表结算，不逐条重新论证。
2. **接受内置技能库退役**：1121 个旧技能文件按「上游已删除的模块」整批 `git rm`，不保留兼容层。核实过这批包在 work 侧只有「影策 → 意绘」字样替换，没有独立行为；技能在数据库里按 `SKILL.md` 的 `skillId` 归属，删目录不影响已安装记录。`backend/builtin/意绘短剧制作工作流/` 保留 work 的目录名，内容取上游 17 个文件并重放品牌，`embed.go` 的 `//go:embed` 与 `skills_seed_test.go`、`cloud_agent_storyboard_skill_contract_test.go` 里的目录名一起跟随。
3. **品牌重放覆盖上游新增文案**：全仓库把 `影策` 替换为 `意绘`，唯一例外是「摄影策略」这类正常汉语词汇（判定口径见[品牌改名](../feature/2026-10-28-brand-name-yihui.md)）。命中 122 个文件，包括 `backend/internal/auth/libtv_oauth.go` 的 OAuth 提示、`backend/internal/ecommerceskills/catalog.json`、`backend/builtin/curated/manifest.json`、10 篇新参考文档、灵感内容署名与 `web/public/welcome/credits.html`。
4. **插件产物按源码重建，不逐包改字节**：40 个包（39 个产物含旧品牌 + `lxmone-video-suite` 的英文作者名）先重放品牌，再逐包 `sh plugin-packages/build-packages.sh --protocol <包 ID>`（内含 `embed-documentation.mjs` 重嵌文档与按目录 `zip -X` 打包），最后用脚本逐条目比对 118 个协议产物与源码目录，全部字节一致、旧品牌命中 0。支付插件的 5 个产物由 Go 交叉编译产生，本次源码没有功能改动，保持上游字节（`official-payment-zhifufm` 保留 work 之前重建的产物）。
5. **产物哈希是测试合同，随产物一起改**：`backend/internal/app/protocol_runtime_test.go` 的 `deployedDigest` 断言的是「当前随包发布的 seedance 2.0.2 摘要」，重建后摘要变化，改成新产物哈希 `b95cf0f4…`。它是二开产物的身份，不是上游常量。
6. **灵感内容包按源码重建**：署名文件带品牌，重跑 `bun scripts/inspiration-content.mjs pack` 生成新 `web/bootstrap/inspiration-content-v1.zip`，锁文件只更新 `sha256`/`sizeBytes`/`sources`/`thumbnails`，保留 `version`（2026.10.13）、`repository` 与 `baseline`。这样 `bootstrap` 与锁仍然自洽，离线安装与 byte-for-byte 重打包用例继续通过。
7. **工具链保留较高安全版本**：`backend/go.mod` 保留直接依赖 `golang.org/x/text v0.42.0`，删掉上游那条 indirect 重复项，补入上游新增的 `golang.org/x/time v0.15.0`，`go mod tidy` 后 `go.sum` 只多三行。
8. **元文件按类别结算**：
   - `.gitignore` / `.dockerignore` 取并集：上游新增 `/backend/server`、`backend/cmd/server/server` 与支付插件编译产物忽略项，work 的 `backend/server` 保留。
   - `.github/workflows/quality.yml` 取并集：work 的 `check-env-docs.py` 步骤与上游新增的 `docker/inspiration-release` 离线安装用例同处 `rest` 分片，两侧都留。
   - 根 `README.md` 取 work 侧策略（赞助商、贡献者、3D 预演台赞助用户区块保持删除），产品介绍与能力清单取上游并重放品牌（「3D 预演」→「世界引擎」）。
   - `docs/index.md` 取 work 的参考文档索引结构，补登记上游新增的 10 篇（`agent-mcp`、`request-protocols`、`official-video-protocols`、`image-usage-billing`、`wechat-login`、`evolink-seed-audio`、`minimax-speech`、`minimax-h3-image`、`video-depth`、`inspiration-content`），并把遗产目录篇数校正为 `docs/design/` 28 篇。
9. **`web/src` 冲突按「取上游 + 重放 work 实质改动」结算**：`audio-settings-panel.tsx`、`canvas-video-enhance-dialog.tsx` 在 work 侧只有 Prettier 折行，直接取上游；`canvas-project-domain.ts` 取上游并重放 `normalizeStoryboardCharacters`（模型把 `characters` 返回成字符串数组时的归一化），这是 work 对上游缺陷的修复，上游尚未自行修好。
10. **测试类型门禁收敛到 0，不改门禁范围**：泛型 mock 统一在夹具里声明 `type HttpMock = Mock<(url: string, data?: unknown, config?: unknown) => Promise<any>>` 并显式断言 `spyOn(...) as unknown as HttpMock`，让所有 `mockImplementation` 回调自带参数类型；`apiClient.request` 的替身统一标注 `AxiosRequestConfig`；`globalThis.fetch` 替身标注 `Parameters<typeof fetch>` 后以 `as unknown as typeof fetch` 赋值。其余按真实合同补字段（`CanvasResourceReference.active`、`LocalUser.createdAt/updatedAt`、`AuthSettings.turnstileEnabled/turnstileSiteKey`、`ReferenceAudio.url`、`ChannelModel`/`modelCosts` 的 `billingMode`、`DramaEpisodeRow.revision/updatedAt`、`DramaTake` 列表的 `currentResourceId`、`DramaSkillRef.skillName`、`CreateDramaInput.sourceFormat/episodeMode`、`CanvasProject.backgroundMode/showImageInfo/previsScenes`、`CanvasNodeAssetResult.syncPending`、`PublicLogicalModelPriceTier.resolution/videoSeconds`、`ComposerProps.referenceDropBusy/onReferenceDrop`），并修正上游测试里已失效的 `config.videoRatio`/`config.videoQuality`/`updateConfig("temperature")` 引用。
11. **功能地图跟随入口变化**：登记团队空间 9 条路由（`/teams`、`/teams/:teamId` 及 canvas、canvas/:id、assets、create、members、wallet、`*`）与 `teamsEnabled` 开关，补登 `/admin/request-protocols`、`/admin/official-assets`、`/admin/official-asset-recommendations`、`/admin/mcp` 四个后台页，把指向已删除 `creation-inspiration-tunnel.tsx` 的锚点改为 `creation-workspace-empty.tsx`。
12. **冲突结算表补两行事实**：`docs/AGENT_LOCAL_DEVELOPMENT.md` §3 把「灵感内容包」并入「品牌文案与插件产物」类，写明重建命令与锁文件字段边界；「上游已删除的模块」类补上内置技能库退役与 `skillId` 归属的判据。

## Alternatives considered

- **冲突整文件取上游**：一次解决 216 个冲突。否决理由：会把赞助商与贡献者区块放回根 README，把 122 个文件与 40 个产物的作者文案退回旧品牌，让 `go.mod` 把 `x/text` 降回 0.40.0，也会丢掉 `normalizeStoryboardCharacters`。
- **冲突整文件取 work**：绝不撤销二开策略。否决理由：内置技能库退役、curated 精选包、团队空间、MCP、请求协议管理、灵感内容包这些上游能力全部进不来，而且 diff 看起来仍是一次成功同步。
- **保留被删除的 1121 个内置技能文件**：不动这批文件最省事。否决理由：上游同时删掉了它们的策展入口与封面，保留下来既没有调用方也没有列表展示，等于维护死内容和它们的品牌副本；已安装技能按 `skillId` 归属，目录删除不影响存量数据。
- **改 `inspiration-credits.txt` 的品牌，但保留上游 zip 与锁**：改动量最小。否决理由：`web/test/inspiration-content-package.test.ts` 要求源码重打包与锁逐字节一致，保留上游包会让该用例失败，并让署名文件与包内 `credits.txt` 长期不一致。
- **给灵感内容包换新版本号并指向 fork Release**：语义上最干净。否决理由：仓库里 `bootstrap` 包优先于远端下载，换版本号需要同时发布 Release 资产，否则 `bootstrap` 缺失时会 404；这批内容本身与上游同版同清单，只有署名文案不同，与插件产物的处理保持一致即可。
- **把 `deployedDigest` 保留上游值，改用别的断言**：避免改测试常量。否决理由：该常量就是「当前发布产物摘要」的合同，产物重建后必须同步，否则升级用例无法反映真实字节；改成弱断言会让产物漂移不再被发现。
- **在测试里用 `any`/`as never` 散点强转清掉 140 个类型错误**：改动量最小。否决理由：同一类缺口在 8 个夹具里重复出现，散点强转会把真实合同漂移（少了 `active`、`url`、`billingMode` 这类必填字段）藏起来；集中声明 `HttpMock` 与补齐字段才能让下一次同步继续用同一条门禁。
- **重跑 `plugin-packages/generate-catalog.mjs` 让目录与产物一起刷新**：一次覆盖所有包。否决理由：该生成器与仓库现存文件不幂等（品牌改名时已实测 147 处漂移），会把无关改动混进同步；逐包 `build-packages.sh --protocol` 已足够。

## Consequences

- 收益：v1.9.0 的能力进入 work（团队空间与空间积分、MCP 连接与市场、请求协议管理、官方素材与推荐位、灵感内容包、相对深度视频、EvoLink 与 MiniMax 语音、世界引擎运镜段），品牌、内容边界、部署身份与安全依赖保持不变；内置技能库按上游路线退役，技能广场改为 curated 精选包，后续同步不再需要维护 40 多个中文技能包的品牌副本。
- 代价：`backend/builtin/` 只剩一个内置工作流，旧的 44 个中文技能包不再随包发布；每次同步若上游重建插件产物，`deployedDigest` 与灵感内容锁文件都要跟着改；测试夹具里多了一处显式的 mock 类型别名，属于测试基建而非产品代码。
- 上限：本地没有 PostgreSQL 与 Redis，依赖这两项服务的用例按设计跳过；支付插件双架构产物未在本地重建（CI 兜底）；没有真实浏览器验收团队空间、MCP 授权、请求协议回执查询与 curated 技能安装；`bun scripts/verify-before-push.mjs` 本轮未全量运行，改用逐项门禁，推送前补跑。

## Verification

- `cd web && bun run typecheck`、`bun run typecheck:test`（140 → 0）、`bun run lint`、`bun run build` 通过；`bun test` 3847 项全部通过（572 个文件、98681 次断言），含 `feature map drift checks` 与灵感内容包 byte-for-byte 用例。
- `cd backend && go build ./...`、`go test ./...`、`gofmt -l` 通过；`TestSeedanceUpgradeRetainsInstalledRelease` 用新 `deployedDigest` 通过。
- 产物核对：118 个协议插件产物与源码目录逐条目字节一致；旧品牌在产物内命中 0；5 个支付插件产物与上游字节一致（`official-payment-zhifufm` 保留 work 之前重建的产物）。
- 品牌扫描：`git grep 影策` 仅命中三篇历史决策笔记与「摄影策略」这一正常词；`Yingce` 只剩数据库迁移标识符。
- 功能地图：93 条路由、292 个代码锚点、7 个 feature flag 校验通过。`python3 .github/scripts/check-env-docs.py`（28 个变量）与决策笔记三线校验（23 篇）通过。
- 部署面：`docker compose --env-file <占位 env> -f <file> config --quiet` 覆盖 5 份编排与 2 个叠加组合、`nginx:1.27-alpine nginx -t` 全部通过。
- 变更格式：`web/scripts/check-changed-formatting.mjs` 以 `origin/work` 为基准检查本次改动的 web 文件通过。
- `bun scripts/verify-before-push.mjs --base origin/work` 14 项中 13 项通过；唯一失败的 `web:inspiration-release` 源于本机 `go` 为 1.22.3（`.tool-versions` 要求 1.26.11），该用例以 `GO111MODULE=off` 运行不触发工具链切换，用模块缓存里的 go1.26.11 运行同一用例通过。预演台 Chrome E2E 与其它检查并行时曾报「道具 tab not clickable」，单独运行 75 项断言全通过，属资源竞争。
- 推送后 CI：`Quality checks` 首次运行在 `Vulnerability and secret scan` 变红——`bun audit --audit-level=critical` 命中新通告 GHSA-ghv9-86vm-4v8m（`cross-spawn >=7.0.0 <7.1.0`，Windows 批处理命令注入），eslint、shadcn、`@excalidraw/excalidraw`、`@react-three/drei` 四条链路都解析到 7.0.6。按「工具链与安全依赖」规则补 `overrides.cross-spawn = 7.1.2` 并只改锁文件里对应的两条记录（不夹带其他包 URL 归一化），`bun run audit:gate` 回到 0 critical，typecheck、lint、build 与 `bun test` 3847 项复跑通过。第二次推送后 `Quality checks`（11 个作业）、`Verify Agent Notes`、`Verify Feature Map` 全部通过。
- 未做：本地 PostgreSQL / Redis 依赖用例、支付插件双架构重建、真实浏览器与真实上游验收。
