# BUG_REPRO

## Bug 是什么
校准状态机错位：完成测量后应进入 `reviewing` 中间态，但 `Complete` 写回旧状态 `active`；状态机转换表漏掉 `reviewing` 的边；进行中口径漏算 `reviewing`——记录复核关不掉、列表/统计对不上。

## 如何触发
- 完成测量后复核关闭记录（可复现：`go test -count=1 -run '^TestMeasureEntersReviewingAndClosable$' .`）；
- 按进行中（active）过滤列表。

## 错误信息
- 完成测量后记录状态仍是 `active` 而非 `reviewing`；
- `reviewing` → `closed` 转换被拒（`operations status transition is not allowed`）；
- 进行中查询与统计漏掉 `reviewing` 记录。
