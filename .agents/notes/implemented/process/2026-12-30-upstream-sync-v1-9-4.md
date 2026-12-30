# Agent Note: main v1.9.4 合入 work，按类别结算 57 个冲突并统一上游实现

Status: implemented

## Problem

`work` 基线为 `b9bd8c56`（上次同步合入 v1.9.0），本批 `origin/main` 与 `upstream/main` 同为 `a343082c`（`VERSION` = `v1.9.4`）：203 个尚未进入 work 的上游提交，三方合并相对 work 基线改动约 2150 个文件（+247k / −74k）。这批上游以工作台与画布交互重整、管理后台 shadcn 化、本地桥接（yingce-bridge）成型和协议插件扩容为主，冲突集中在四类：

1. **上游清理历史文档**：`61fe7642` 把 `docs/adr/` 0001–0007、`docs/design/` 10 篇、`docs/plans/` 2 篇、`CONTEXT.md` 与 `web/src/styles/globals-5.css` 作为过时材料删除；work 在这些文件上只有品牌改名或早期同步重放，全部是 `UD` 冲突，`docs/index.md` 的遗产目录计数随之失效。
2. **新插件与品牌面继续扩大**：上游新增 ModelHub、HaryAI、Magic Hour、Atlas Cloud、Loopling、百炼 HappyWan、Seedance v2 网关、Xindu、WorldRouter、OpenAI 语音转文字、火山方舟音频等协议包，manifest、README 与内嵌文档都带旧品牌；6 个既有插件包与本批源码同时被两侧修改而冲突。
3. **上游自行修复同一处账本溢出**：`3cd623d9` 用 `truncateRefundReason` 修复退款流水备注截断（保留列宽并追加 `...`），与 work 的 `b9bd8c56`（`clipColumnText` 硬截断，覆盖退款、核对备注与不确定状态三处）重叠。
4. **测试与夹具的门禁缺口照旧**：上游不跑整目录 `typecheck:test`，合并带进 92 个测试类型错误，其中包含一个从 `vitest` 导入的测试文件；上游还把 `AuthSettings.turnstile*` 收敛为 `captcha` 对象、拆出 `ExpandedPromptPopupContainer`、补齐 `GenerationTaskOutput.mediaType` 等契约字段。

同步前的固定检查照旧执行：`main` 仍是上游纯镜像（`merge-base --is-ancestor origin/main upstream/main`），上游 `Publish container images` 仍为 `disabled_manually`。

## Decision

1. **同步只走 merge**：按固定流程执行 `git switch main && git merge --ff-only upstream/main`（本地 `main` 从 `05e4426a` 快进到 `a343082c`，`origin/main` 已是同一提交，无需推送）与 `git switch work && git merge upstream/main`，不 rebase、不强推、不额外发 tag；冲突按 [冲突结算规范](./2026-10-28-upstream-conflict-resolution-policy.md) 的类别表结算。
2. **接受上游历史材料清理**：22 个 `UD` 冲突按「上游已删除的模块 / 上游遗产」整批 `git rm`（`docs/adr/` 0001–0007、10 篇 `docs/design/`、2 篇 `docs/plans/`、`CONTEXT.md`、`globals-5.css`），不为旧路径写兼容层。`docs/index.md` 取 work 的参考文档索引结构，更新遗产计数（ADR 3 篇、设计 13 篇、计划 2 篇、移除 `docs/superpowers/`），并登记上游新增的 4 篇参考文档（百炼 HappyWan、火山方舟音频、画布音频分离、本地桥接 CLI）。
3. **品牌重放全仓库覆盖**：按 [品牌改名](../feature/2026-10-28-brand-name-yihui.md) 的判定口径（唯一例外是「摄影策略」这类正常汉语词汇），把 `影策` 替换为 `意绘`，命中 84 个文件，含 12 个新插件源码/产物说明与 `web/index.html` 的上游默认标题、站点元数据、桥接脚本与桌面客户端文案。
4. **插件冲突与产物按源码重建**：6 个既有插件的冲突文件取上游后重放品牌；`embed-documentation.mjs` 重嵌 138 个协议包文档，对 19 个内容发生变化的包用 `sh plugin-packages/build-packages.sh --protocol <包 ID>` 重建产物；其余包用「产物条目内容逐字节等于源码目录」校验后恢复原字节，不制造时间戳噪音。133 个协议产物逐条目与源码目录比对全部一致、旧品牌在产物内命中 0；`seedance-videos-compatible` 2.0.2 字节未变，`deployedDigest` 无需调整。支付插件只接收上游 `official-payment-alipay-page` 的新二进制。
5. **仓库协议跟随上游**：`LICENSE` 自动合并为上游 MITNC-1.1（work 从未改过许可证正文），README 的许可证段取上游文本并移除其中附加的贡献者与赞助用户区块；在冲突结算表补「仓库协议与许可证」一行，明确 fork 不改写许可证正文、README 展示内容仍按 work 策略删除。
6. **README 只取产品内容**：上游把「下个版本：世界引擎」区块替换为交流群与赞助商；按 work 策略删除交流群、赞助商与贡献者展示，产品介绍、截图与能力清单取上游并重放品牌，保留 work 的海报式三栏链接。
7. **`AGENTS.md` 取 work 侧**：上游新增的「权威文档层级」块引用的 `docs/content/docs/backend/architecture.mdx`、`docs/content/docs/backend/coding-standards.mdx` 与 `docs/ui-design-system.md` 在上游仓库本身不存在，不吸收；work 的规则与 work 保护约定保持原样，只删除已随上游删除的 `docs/superpowers/specs/` 提法。
8. **前端源码冲突取上游加重放 work 实质改动**：
   - `canvas-node-prompt-panel.tsx` 把 `videoTaskType` 与 `onVideoTaskTypeChange` 重放到上游新的浮层容器契约（`autoAdjustOverflow` + `expandedPromptPopupContainer`）上；
   - `canvas-project-generation.ts` 合并两侧 import（保留 `resolveModelRequestConfig` 与上游 `isRunningHubConfigReady`）与返回值（保留 `videoTaskType`/`providerOptions` 注入与上游 `videoDraftMode`）；
   - `canvas-sync-rebase.ts` 在 work 侧只有 Prettier 折行，直接取上游。
9. **账本溢出改为上游实现**：退款路径取上游 `truncateRefundReason`（保留列宽、追加 `...`，上游有自己的 PostgreSQL 用例），work 只保留 `clipColumnText` 覆盖上游未处理的 `MarkBillingUncertain`（`billing_orders.error` ≤ 1000）与 `RecordBillingResolution`（`resolution_note` ≤ 500）。原回归用例改名 `TestBillingTextClippedToColumnLimits`，按两条契约分别断言，并在 [原 bug-fix 笔记](../bug-fix/2026-12-20-billing-refund-note-overflow.md) 标注退款路径已被上游覆盖。
10. **工具链保留较高安全版本**：`web/package.json` 保留 work 的 `test:gate`（从 `pretest` 改名而来，补上游的 `--timeout 15000`）、`audit`/`audit:gate`/`typecheck:test` 与安全 override（tiptap 3.30.5、axios 1.20、react-router 8.3、cross-spawn 7.1.2、proxy-addr 2.0.8 等），`test` 取上游 `bun test --timeout 15000`，补入上游新增依赖 `@noble/hashes`、`demucs-web`、`onnxruntime-web`。`bun.lock` 两处冲突保留 work 的 `flatted` / `proxy-addr` 条目并合入上游 `flatbuffers` / `protobufjs`，`bun install --frozen-lockfile` 通过。
11. **测试类型门禁收敛到 0，不改门禁范围**：92 个错误全部修在 `web/test/**` 与纯类型替身：axios adapter 替身的 `ok()` 参数标注 `InternalAxiosRequestConfig`；`spyOn(http, …)` 统一走夹具内 `HttpMock` 别名；`axios.request.mockRestore()` 按「spyOn 就地替换属性」的真实运行时形态加注释断言；happy-dom 与 lib DOM 的宿主边界（`matchMedia`、`animate`、`getContext`、`PointerEvent` 初始化、`DOMRect`、`EventTarget`）逐处 `as unknown as` 并注明理由；`voice-transcription.test.ts` 从 `vitest` 改回 `bun:test`；按真实合同补齐 `batchOpening`/`batchRecovering`、`mediaType`、`CanvasCreateCommand`、`CanvasProject` 字段、`containerRef`、`onSetFrameColor`、`updatedAt` ISO 字符串与 `importSource` 分支字段，并删掉 `AuthSettings` 已移除的 `turnstileEnabled`/`turnstileSiteKey`。`canvas-text-mention`、`creation-canvas-tools` 等期望值只做类型层修正。
12. **配置面与功能地图同步**：`.env.example` 登记上游新增的 `CANVAS_WEB_INDEX_PATH` 与桥接发布清单三变量（`CANVAS_BRIDGE_VERSION`、`CANVAS_BRIDGE_DOWNLOAD_BASE_URL`、`CANVAS_BRIDGE_SIGNED`，注释行给出默认值）；功能地图登记 `/toolbox/media-parse`、`/bridge`、`/bridge/pair`、`/admin/discover-canvases`、`/admin/settings/sms`、`/admin/settings/database-backup` 与 `localBridgeEnabled`，把 `agent-memory-pane.tsx` 锚点改到 `web/src/components/settings/`，并收录上游新增的 4 篇参考文档入口。

## Alternatives considered

- **冲突整文件取上游**：一次解决 57 个冲突。否决理由：会退回 work 品牌（84 个文件与 19 个插件产物）、丢掉 `videoTaskType` 功能与未覆盖的列宽截断、把 `test:gate` 与安全 override 改回上游旧版，并重新引入 README 赞助商与贡献者区块。
- **冲突整文件取 work**：保住二开策略最省事。否决理由：`canvas-node-prompt-panel` 的浮层容器修复、插件协议升级、桥接 CLI 与全部后台/画布重构都进不来，合并看起来成功但功能停在 v1.9.0。
- **保留被上游删除的历史文档与 `CONTEXT.md`**：避免断链。否决理由：上游已把它们判定为过时材料并从索引移除，保留下来会成为没有入口的重复品牌副本；决策记录的唯一真相源是 `.agents/notes/`。
- **退款路径继续用 work 的硬截断**：与 work 原测试完全一致。否决理由：上游已有同一处的实现与专门的 PostgreSQL 回归用例，按冲突规则「上游已自行修好同一处取上游实现」，两边并存会让同一列宽出现两种截断语义（是否带省略号）。
- **把 `LICENSE` 留在 MIT，只合并上游代码**：保持二开仓库原有许可。否决理由：许可证正文从未被 work 修改，跟随上游协议是仓库级事实；若强行保留 MIT 会与上游同步后其他声明文档（README 徽章、`SECURITY.md` 等）不一致，需要单独立项决定而不是在一次同步里悄悄回退。
- **用 `--timeout` 只改 `test` 不改 `test:gate`**：最小改动。否决理由：`test:gate` 是 work 的快速回归入口，沿用上游为整套测试放宽的超时阈值才能避免上游新增重测试在门禁里偶发超时。
- **重跑 `generate-catalog.mjs` 刷新插件目录与 `provider-catalog`**：一次覆盖新插件。否决理由：与上次同步一致，该生成器与仓库现存文件不幂等，会把无关漂移混进同步；插件产物已按包重建并逐条目校验。

## Consequences

- 收益：v1.9.4 的产品能力进入 work（外观与皮肤、画布页签/侧栏/小地图/快捷键/在线剪辑/预演台、管理后台重构、本地桥接 CLI/MCP/桌面端、12 个新协议插件、语音转文字与音频模型），品牌、README 内容边界、部署身份、安全依赖与测试类型门禁保持不变；退款截断语义与上游收敛为一份实现。
- 代价：`docs/adr/`、`docs/design/`、`docs/plans/` 仅剩上游当前保留的篇目（3 / 13 / 2），旧决策只存在于 git 历史；`LICENSE` 变为 MITNC-1.1，fork 的下游使用者需知悉协议变化；`test:gate` 超时放宽到 15s；新增桥接发布 workflow `.github/workflows/bridge-release.yml`（上游资产，未在本地触发）。
- 上限：本地没有 PostgreSQL 与 Redis，依赖这两项服务的用例按设计跳过（含上游新增的退款备注 PostgreSQL 用例）；支付插件双架构产物未重建；没有真实浏览器验收新的外观、画布交互、后台导航与桥接页面；上游新增协议插件的真实渠道出片待确认。
- 后续注意：Go 测试缓存不感知 `.yingce-plugin` 变化，改过产物后需 `go test -count=1 ./internal/protocol`；本次未调整 `seedance-videos-compatible` 2.0.2 的 `deployedDigest`。

## Verification

- `cd web && bun run typecheck`、`bun run typecheck:test`（92 → 0）、`bun run lint`、`bun run build` 通过；`bun run test` 4220 项全部通过（643 个文件、102366 次断言）。
- `cd backend && go build ./...`、`gofmt -l` 通过；`go test ./...` 所有包通过（`repository` 包在修正回归用例后复跑 `go test ./internal/repository/` 通过）。
- 产物核对：133 个协议插件产物逐条目与源码目录一致；产物内旧品牌命中 0；`seedance-videos-compatible.yingce-plugin` SHA-256 仍为 `b95cf0f4…`，与 `protocol_runtime_test.go` 的 `deployedDigest` 一致；支付插件仅 `official-payment-alipay-page` 随上游变化。
- 品牌扫描：`git grep 影策` 仅命中 `.agents/notes/` 历史记录与 `pending-test.mdx` 的「摄影策略」正常词。
- 功能地图：99 条路由、320 个代码锚点、8 个 feature flag 校验通过；`python3 .github/scripts/check-env-docs.py`（32 个变量）通过；决策笔记三线校验通过（28 篇）。
- 部署面：`docker compose --env-file <占位 env> -f <file> config --quiet` 覆盖 5 份编排与 2 个叠加组合、`nginx:1.27-alpine nginx -t` 通过。
- 推送后 CI：`Quality checks` 首次运行在 `Vulnerability and secret scan` 变红——`govulncheck` 报 `golang.org/x/net@v0.60.0`（GO-2026-7051/7052，修复于 v0.64.0）、`github.com/go-jose/go-jose/v4@v4.1.4`（GO-2026-6810/6812/6813，修复于 v4.1.6）与 Go 1.26.11 标准库（net/http、mime/multipart，修复于 Go 1.26.12）。按「工具链与安全依赖」类结算：`.tool-versions` 与 `backend/go.mod` 升到 1.26.12、`AGENTS.md` 同步，升级 x/net v0.64.0、go-jose v4.1.6 及随行 x/crypto v0.60.0、x/sync v0.25.0、x/sys v0.50.0、x/text v0.44.0；`govulncheck ./...` 输出 `No vulnerabilities found`，`go test ./...` 全过。`bun audit --audit-level=critical` 另报 `vite 8.1.5` critical（GHSA-p4f5-76q4-ffq7，修复于 8.1.7）；升到 8.1.7 而非 8.4.6（后者改变 Vite preload helper 形态，触发 work 自研 `canvas-resilient-preload` 适配器断言失败），锁文件只保留 vite/rolldown/lightningcss 变更并还原 23 条 URL 归一化噪音；`audit:gate` 归零，`build`、`test:gate` 与预演台 E2E 75 项复跑通过。
- 未做：本地 PostgreSQL / Redis 依赖用例、支付插件双架构重建、真实浏览器与真实上游渠道验收；`scripts/verify-before-push.mjs` 全量脚本未跑，改用逐项门禁。
