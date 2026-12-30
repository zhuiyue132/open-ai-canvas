# Agent Note: 失败退款写入超长错误导致账本溢出、订单卡在 running

Status: implemented

## Problem

任务被上游判失败后，失败原因作为退款流水备注写入 `credit_ledger_entries.note`
（PostgreSQL `varchar(500)`）。Seedance 的参数校验错误原文 520 字，超过列宽：

```
ERROR: value too long for type character varying(500) (SQLSTATE 22001)
```

写账本失败使整笔退款事务回滚，`billing_orders.status` 停在 `running`，
任务日志追加「任务计费收尾失败」，钱虽为 0 但账务状态不一致。
`taskBillingCoordinator.RefundBilling` 只截断到 1000 字（对应 `billing_orders.error`
的列宽），且 `kernel.TruncateRunes` 会在截断后追加 `...`，实际长度超过上限。
本地部署共有 6 笔 0 元订单因此卡在 `running`。

## Decision

在 repository 写库边界统一按目标列宽硬截断文本（按 rune 计数，不追加省略号），
不依赖调用方各自截断：

- `billing_orders.error` ≤ 1000（`MarkBillingUncertain`；退款路径见下）
- `billing_orders.resolution_note` ≤ 500（`RecordBillingResolution`）
- 退款路径（`refundBillingOrder` 的 `error` 与 `credit_ledger_entries.note`）已被上游
  `3cd623d9` 的 `truncateRefundReason` 覆盖：上游按列宽截断并追加 `...`，
  2026-12 上游同步时结算为「取上游实现」，本仓库只保留 `clipColumnText` 覆盖
  上游未处理的 `MarkBillingUncertain` 与 `RecordBillingResolution`。

`billing_orders.error` 仍保留最多 1000 字的上游错误；退款流水备注保留前 500 字。
新增 `TestRefundBillingClipsLongErrorToColumnLimits` 覆盖超长多字节错误文本的退款落库。

## Alternatives considered

- **只在 `taskBillingCoordinator.RefundBilling` 把截断降到 500 字** — 会连
  `billing_orders.error`（列宽 1000）一起丢失信息，而且其他直接调用 repository 的路径仍可能溢出；
  列宽是持久化约束，应留在 repository 边界处理。
- **把相关列迁移成 `text`** — 需要新增迁移并改变现有表结构，成本高于截断，且备注本来就不适合存整段错误。
- **修改 `kernel.TruncateRunes` 不再追加省略号** — 影响大量展示与校验文案的现有行为，风险超出本次修复范围。

## Consequences

- 超长失败原因不再阻断自动退款，任务失败后订单能正常进入 `refunded`。
- 账本备注可能截掉错误末尾的 Request id，完整错误仍可在 `billing_orders.error` 和任务日志查看。
- 已按同样口径修复本地 6 笔卡在 `running` 的 0 元订单并补齐退款流水；无 schema 变更。
