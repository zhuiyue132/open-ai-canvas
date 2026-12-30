# Agent 本地开发说明

本文件位于 `docs/`，被 `.gitignore` 的 `docs/*` 规则忽略，**不随仓库分发、也不会进入提交或上游合并**：换机器或重新 clone 后需要按本文重建本地配置。

Agent runtime 的依赖安装、内嵌模式启动和数据目录约定见 [AGENTS.md](../AGENTS.md) 第 2 节「开始工作前」，这里不重复，避免两处内容漂移。本文只记录**本仓库特有的远端/分支约定**。

## 1. 仓库身份

这是 `ddcat-ai/open-ai-canvas` 的 GitHub fork（`zhuiyue132/open-ai-canvas`），按二开仓库使用：日常提交进自己的仓库，每期把上游变更同步进来。

```
origin    https://github.com/zhuiyue132/open-ai-canvas.git   # 二开仓库，唯一推送目标
upstream  https://github.com/ddcat-ai/open-ai-canvas.git     # 源仓库，只读
          └─ pushurl = no_push
```

配套的本地配置（存在 `.git/config`，不随仓库分发）：

| 配置 | 作用 |
| --- | --- |
| `remote.pushDefault=origin` | 即使分支跟踪的是 `upstream/*`，`git push` 也只推自己的仓库 |
| `remote.upstream.pushurl=no_push` | 误敲 `git push upstream` 会直接失败，防止把二开代码推到上游 |
| `fetch.prune=true` | 上游删分支后自动清理本地 `refs/remotes/upstream/*` |

重建方式（新 clone 或换机器时）：

```bash
git remote rename origin upstream          # 视 clone 来源而定
git remote add origin https://github.com/zhuiyue132/open-ai-canvas.git
git config remote.pushDefault origin
git config fetch.prune true
git remote set-url --push upstream no_push
```

需要给上游提 PR 时，临时恢复推送地址，用完改回：

```bash
git remote set-url --push upstream https://github.com/ddcat-ai/open-ai-canvas.git
# ... git push upstream <branch>
git remote set-url --push upstream no_push
```

## 2. 分支模型

| 分支 | 角色 | 允许的操作 |
| --- | --- | --- |
| `main` | 上游 `main` 的**纯镜像** | 只允许快进对齐上游；**永不承载本地提交** |
| `work` | 二开主线（fork 默认分支） | 日常开发、合并、推送都在这里；**只允许快进推送**，强推由 ruleset 拒绝 |

二开工作流：从 `work` 切特性分支 → PR/合并回 `work` → 需要发版时在 `work` 打日期版本号 tag（`vYYYY.MM.DD-HHMM`，北京时间）。

`work` 上挂着仓库级 ruleset「work 主线保护」（`non_fast_forward`，只作用于 `refs/heads/work`）：
任何非快进推送都会被服务端拒绝，包括 `git push --force` 与 `--force-with-lease`。
重写历史属于人工介入场景，需要临时停用规则：

```bash
ruleset=$(gh api repos/zhuiyue132/open-ai-canvas/rulesets --jq '.[] | select(.name=="work 主线保护") | .id')
gh api -X PUT "repos/zhuiyue132/open-ai-canvas/rulesets/$ruleset" -f enforcement=disabled   # 用完改回 active
```
注意：`git push --dry-run --force` 不校验 ruleset（本地就短路了），判断规则是否生效要用真实推送。

不变式（手工同步时自己校验，本地钩子会拦住明显误提交）：

```bash
git fetch upstream --prune
git merge-base --is-ancestor refs/remotes/origin/main refs/remotes/upstream/main && echo "main 仍是纯镜像"
```

如果 `main` 上真的落了本地提交，处理方式是**把提交挪到 `work`**，再把 `main` 重新对齐上游（不要直接把二开提交留在 main 上等同步时去解）：

```bash
git switch -c rescue main            # 先把 main 上的提交存下来
git switch work && git cherry-pick <提交>
git branch -f main upstream/main     # main 指回上游；HEAD 不能停在 main 上
git push --force-with-lease origin main:main
```

## 3. 上游同步（手工，`work` ← `upstream/main`）

自动同步 workflow（`.github/workflows/fork-sync-upstream.yml`）已于 2026-10-28 下线：它连续多天的定时运行都在 `Sync work` 里撞冲突，随后又在 `Report conflict` 报错（fork 关闭了 Issues，且没有配置 `SYNC_TOKEN`），结果是每晚变红且没有合并任何提交。理由与恢复方式见 [移除定时上游同步](../.agents/notes/implemented/process/2026-10-28-remove-scheduled-upstream-sync.md)。现在上游同步全部手工执行，流程固定为下面三条命令加一遍检查。

```bash
git fetch upstream --prune --tags --force

# 1. main 是上游纯镜像：只允许快进对齐，不带 --force
git switch main && git merge --ff-only upstream/main && git push origin main

# 2. work 只走 merge：rebase 会改写历史，被 ruleset 拒绝
git switch work && git merge upstream/main   # 解完冲突后 git push origin work

# 3. 上游 tag 同步（按需；上游改写同名 tag 会失败，要求人工确认）
git push origin --tags
```

`main` 一旦被污染（有人在上面直接提交），`merge --ff-only` 或推送会失败而不是覆盖；确认后按第 2 节临时停用 ruleset，用 `git push --force-with-lease` 修正，再恢复规则。上游 tag 与二开 tag 不要同名：同步会把上游 `v*` tag 推进本仓库，二开用日期版本号 `vYYYY.MM.DD-HHMM`（北京时间），见第 6 节。

同步前后的固定检查：

- **同步前**：`gh workflow list --repo zhuiyue132/open-ai-canvas --all` 里 `Publish container images` 必须仍是 `disabled_manually`。上游那份流水线按 `push: main` 与 `tags: v*` 触发，启用后每次同步都会往 `ghcr.io/zhuiyue132/*` 重复构建镜像。原来由同步 workflow 的 preflight 自动复查，现在靠这条手工检查（或 `gh workflow disable publish-images.yml -R zhuiyue132/open-ai-canvas`）。
- **同步后**：跑「冲突结算规则」末尾的收尾清单。

### 冲突结算规则（`work` ← `upstream/main`）

冲突不是「随便挑一边」。本仓库对上游是二开分支，分工是「**上游拥有实现，`work` 拥有策略**」；同一个文件同时包含两者时，按文件里的区块分别处理。按类别结算，不逐次从零推理：

| 文件类别 | 典型文件 | 结算 |
| --- | --- | --- |
| 上游产品实现 | `web/src/**`、`backend/**`、`plugin-packages/**`、`docker-compose*.yml`、`nginx.conf`、`backend/internal/handler/openapi.yaml` | 取上游；`work` 在同区域的改动逐段重放（三方合并）。重放后仍冲突的区块按各自策略行处理 |
| 工具链与安全依赖 | `backend/go.mod`、`backend/go.sum`、`web/package.json`、`web/bun.lock`、`.tool-versions`、后端 Dockerfile | 保留已修复漏洞的较高版本，补入上游新增依赖并核对锁文件，不因整文件取上游而降级。依据见 [工具链与安全依赖](../.agents/notes/implemented/process/2026-10-15-repo-artifacts-and-toolchain-pins.md)；本批合并见 [v1.8.1 同步](../.agents/notes/implemented/process/2026-11-06-upstream-sync-v1-8-1.md) |
| 安全扫描已确认误报 | `.gitleaksignore`、被命中的文档样例 | 保留人工确认的精确历史提交 / 路径 / 规则 / 行号指纹；当前样例改用不触发规则的公开占位标识。真实凭据不得豁免，不关闭规则、不按整文件或整提交放行；证据见 [v1.8.1 同步](../.agents/notes/implemented/process/2026-11-06-upstream-sync-v1-8-1.md) |
| 品牌文案与插件产物 | 产品默认品牌、插件 `author`、内嵌 `documentation`、`.yingce-plugin`、灵感内容包（`web/scripts/inspiration-credits.txt` 与 `web/bootstrap/inspiration-content-v1.zip` + `web/inspiration-content.lock.json`） | 保留 `work` 的「意绘」/ `EASYDRAW` 品牌；上游插件协议修复照常吸收。源码取上游后重放品牌，再用 `node plugin-packages/embed-documentation.mjs <包 ID>` 重新内嵌文档、按目录重新 `zip -X` 打包，并逐条目与源码比对（上游 v1.7.3.3 起打包来源由 `package-directories.mjs` 统一，重跑内嵌器已幂等，不再对已提交包做字节手术）。内嵌器输出的 `documentation` 与 `manifest.json` 里的作者文案合在一起才是产物合同，重建后若 `backend/internal/app/protocol_runtime_test.go` 里的 `deployedDigest` 失配，同步改成新产物哈希。灵感内容包用 `bun scripts/inspiration-content.mjs pack --input <目录> --out web/bootstrap/inspiration-content-v1.zip --write-lock web/inspiration-content.lock.json --version <锁内版本> --repository <锁内仓库>` 重建，锁文件只更新 `sha256`/`sizeBytes`/`sources`/`thumbnails`，保留 `version`、`repository` 与 `baseline`；`yingce` 协议、环境变量与部署标识不改。依据见 [品牌改名](../.agents/notes/implemented/feature/2026-10-28-brand-name-yihui.md) 与 [v1.7.3.3 同步](../.agents/notes/implemented/process/2026-11-02-upstream-sync-v1-7-3-3.md) |
| 根 README 的展示内容 | 赞助商、3D 预演台赞助用户、贡献者名单、共享演示账号密码 | 取 `work` 侧策略：这些区块删除，演示站只留链接；上游新增的产品介绍、能力清单与 `assets/screenshots/` 保留。依据见 [`sponsors-contributors-removal`](../.agents/notes/implemented/simplification/2026-10-15-sponsors-contributors-removal.md) |
| 文档索引与参考文档 | `docs/index.md`、`docs/content/docs/**`、`README.md` 的「文档导航」 | 索引取 `work` 侧（只列参考类文档，上游遗产按目录描述、不逐篇链接）；参考文档正文取上游 |
| 上游遗产（只读） | `docs/adr/`、`docs/design/`、`docs/plans/` | 取上游（含新增篇目与上游清理删除）；本仓库不改写、不为它补索引链接 |
| 二开约定与工作流 | `AGENTS.md`、`.agents/**`、`docs/AGENT_LOCAL_DEVELOPMENT.md`、`README.md` 的部署与验证段、`.github/workflows/`（`quality`、`publish-fork-images`、`verify-*`）、`scripts/fork-deploy-image.sh` | 取 `work` 侧；上游在 `.github/workflows/` 的新增与修改按需吸收，但不得启用上游 `publish-images.yml`（每次同步前手工复查，见本节开头） |
| 版本身份 | `VERSION`、`CHANGELOG.md`、上游 `v*` tag | 取上游（发布身份跟随上游版本号）；二开 tag 用日期版本号，见第 6 节 |
| 仓库协议与许可证 | `LICENSE`、README 的许可证段 | 取上游（仓库协议跟随上游，fork 不改写许可证正文）；README 的赞助商/贡献者等展示内容仍按 work 策略删除 |
| 测试与夹具 | `web/test/**`、`backend/**/*_test.go`、`web/src/**/*.test.ts` | 实现对齐后取上游版本；`work` 侧的类型修复不抢上游内容，冲突解决后重跑门禁再补。整目录门禁（`bun run typecheck:test`）在上游不跑，每次同步都会带进测试类型错误：同类缺口集中到 `web/test/types/` 的声明（如 happy-dom 事件派发），其余按真实合同补齐夹具字段，不放宽或排除门禁；`tsconfig.test.json` 开了 `incremental`，本地判断真实错误数前先删 `tsconfig.test.tsbuildinfo`。依据见 [v1.8.4.1 同步](../.agents/notes/implemented/process/2026-11-11-upstream-sync-v1-8-4.md) |
| 上游已删除的模块 | 旧 `web/src/pages/projects/detail/`、随其删除的测试与文档锚点、v1.9.0 起退役的 `backend/builtin/` 内置技能库（只留 `意绘短剧制作工作流` 与 `curated/`） | 接受上游删除，不为旧路径写兼容层，也不把旧测试移植到新模块；新模块的行为面由上游用例加同步时补的专项覆盖。内置技能的稳定身份是 `SKILL.md` 的 `skillId`，已安装技能在数据库里按 ID 归属，删目录不影响存量记录；代码与测试不得再按中文目录名引用已退役的包 |
| 上游缺陷的二开修复 | `.agents/notes/implemented/bug-fix/` 里记录的上游 bug 修复 | 保留 `work` 修复；若上游已自行修好同一处，取上游实现并在笔记里标注被上游覆盖 |

判定顺序：

1. 冲突文件属于上表某一类 → 直接按表结算，不再论证。
2. 表里没有 → 先 `rg -n "上游|同步" .agents/notes` 与 `AGENTS.md`，看有没有既有决定覆盖。
3. 都没有 → 默认「上游实现 + `work` 策略」：代码取上游，任何会削弱二开策略的内容（README 内容边界、部署身份、`work` 保护、文档真相源、功能地图）取 `work`；并在同一次同步里把这条规则补进本表、写进同步笔记。

冲突解决之后的收尾（少一项就会在 CI 或下一次同步爆出来）：

- `cd web && bun run typecheck:test` 修到 0：上游不跑这个整目录门禁，每次同步都会带进测试类型错误。
- `bun run .agents/skills/feature-map/scripts/verify-feature-map.ts`：新增路由、feature flag、被删文件的锚点全部对齐。
- `python3 .github/scripts/check-env-docs.py`、决策笔记三线校验、`cd backend && go test ./...`、`cd web && bun run build && bun test`。
- 冲突里的每个非机械取舍写进 `.agents/notes/implemented/process/` 的同步笔记（例：[v1.7.2 同步](../.agents/notes/implemented/process/2026-10-28-upstream-sync-v1-7-2.md)），供下一次同步直接引用。

## 4. 本地钩子：禁止在 main 上提交

`.git/hooks/pre-commit`（本地文件，不进仓库）：

```bash
git switch main                    # 钩子会拒绝提交并提示切到 work
ALLOW_MAIN_COMMIT=1 git commit ... # 逃生阀，仅调试用
```

新 clone 后重建：

```bash
cat > .git/hooks/pre-commit <<'HOOK'
#!/usr/bin/env bash
set -euo pipefail
[[ "${ALLOW_MAIN_COMMIT:-}" == "1" ]] && exit 0
[[ "$(git symbolic-ref --quiet --short HEAD || true)" == "main" ]] || exit 0
cat >&2 <<'MSG'
拒绝在 main 上提交：main 是上游 open-ai-canvas 的纯镜像分支，只允许快进对齐上游。
二开提交请放到 work：git switch work
临时绕过：ALLOW_MAIN_COMMIT=1 git commit ...
MSG
exit 1
HOOK
chmod +x .git/hooks/pre-commit
git hook run pre-commit            # 自检：在 main 上应报错退出
```

## 5. 常见坑

- **不要在 `work` 上强推**（现在会被 ruleset 拒绝，见 §2）。上游同步固定走 `merge`：`rebase` 需要改写历史，规则会直接拒绝；若工作区已被 rebase 过，先 `git reset --hard origin/work` 回到远端状态再合并。
- **`main` 的跟踪关系**：本地 `main` 跟踪 `origin/main`（fork 的镜像分支），`git pull` 拿到的是 fork 的镜像，不是上游；要拉上游必须显式 `git fetch upstream`。
- **不要在 fork 里复用上游的发布流水线**。`publish-images.yml` 必须保持 `disabled_manually`（手工同步时自己复查），二开发布需要一份独立名字的工作流，见 §6。
- **上游 tag 与二开 tag 不要同名**。同步会把上游 `v*` tag 推到这个仓库；二开用日期版本号 `vYYYY.MM.DD-HHMM`（北京时间），与上游 `v1.x` 号段不相交，见 §6。
- **不要照 README 的一键命令部署二开版本**。`scripts/install-server-image.sh` 默认指向 `ghcr.io/ddcat-ai/...` 和上游 Compose，装出来的是上游代码且不会报错；二开部署走 `scripts/fork-deploy-image.sh`，见 §6。
- **`web/vercel.json` 是上游初始提交里的 Vercel 配置，本仓库不使用也不维护**。部署只走 Docker + nginx（根 `Dockerfile` + `nginx.conf`）；照该文件把前端部署到 Vercel 不会有 `/api` 代理，接口全部 404。

## 6. 二开发布与部署身份

二开改动要能真正上线，镜像、Compose、更新器三样都必须指向二开仓库；只覆盖其中一样会得到"半上游"部署（例如新后端配旧 nginx 配置）。约定如下：

| 身份 | 二开取值 | 为什么不能沿用上游 |
| --- | --- | --- |
| 版本 tag | 日期版本号 `vYYYY.MM.DD-HHMM`（北京时间），例如 `v2026.10.22-1706` | 手工同步会 `git push origin --tags` 把上游 `v*` tag 推到本仓库，同名会互相覆盖；日期号段与上游 `v1.x` 不相交 |
| 镜像标签 | 同一个串去掉 `v`（`2026.10.22-1706`） | 安装脚本与更新器都会删 `v` 前缀再拉镜像，与上游 `v1.6.9` → `1.6.9` 一致 |
| 镜像仓库 | `ghcr.io/zhuiyue132/open-ai-canvas-{backend,web,yingce-agent}` | 上游镜像里没有二开代码 |
| Compose | `raw.githubusercontent.com/zhuiyue132/open-ai-canvas/<tag>/docker-compose.deploy.yml` | 上游 Compose 指向上游镜像 |
| Host Updater | `raw.githubusercontent.com/zhuiyue132/open-ai-canvas/<tag>/scripts/install-host-updater.sh` | 更新器按 `<IMAGE_REPOSITORY>` 拉取，仓库不一致会拉回上游 |

为什么日期必须点分成三段：`hostupdate.CompareVersions` 只把「≥3 段点分数字」的 tag 当正式版本号，`v20261022-1706` 这类紧凑写法会被归成非发布标签，更新判断失效。

发版（在 `work` 上打 tag，推送后由 `publish-fork-images.yml` 完成质量检查、双架构镜像、Release 资产）：

```bash
git switch work && git pull --ff-only
tag="v$(TZ=Asia/Shanghai date +%Y.%m.%d-%H%M)"
git tag -a "$tag" -m "$tag"
git push origin "$tag"
```

部署入口（把 `IMAGE_REPOSITORY`/`COMPOSE_URL`/`UPDATER_INSTALL_URL` 三个默认值一次改对，并在解析结果仍指向上游时直接失败）：

```bash
# 先看解析结果，不安装
CANVAS_IMAGE_TAG=v2026.10.22-1706 scripts/fork-deploy-image.sh --check-only

# 部署
CANVAS_IMAGE_TAG=v2026.10.22-1706 \
  curl -fsSL "https://raw.githubusercontent.com/zhuiyue132/open-ai-canvas/v2026.10.22-1706/scripts/fork-deploy-image.sh" \
  | sudo bash
```

镜像与 Release 资产是这条路径的前置条件：没有对应 tag 的镜像与 `SHA256SUMS` 时，`fork-deploy-image.sh` 会在 `docker compose pull` 阶段失败——这是预期行为，不要用"回退到上游镜像"绕过。

版本号只由 tag 名字决定（不再读 `VERSION`）：`VERSION` 仍然跟着上游，二开发版不需要改它，也不会因为上游 bump 而连带改变二开版本号。
