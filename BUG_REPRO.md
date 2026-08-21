# BUG_REPRO

## Bug 是什么
列表过滤污染底层数组：`CalibrationQuery.Filter`/`FilterByOwner` 与 `opsFilter` 用 `items[:0]` 原地复用底层切片，过滤后源数据被改写；列表 handler 的分组统计又基于过滤后的切片，数据串场。

## 如何触发
- 先按状态过滤再读取原数据（可复现：`go test -count=1 -run '^TestFilterDoesNotPolluteSource$' .`）；
- 连续做两次不同条件的过滤或过滤后翻页。

## 错误信息
- 过滤后原切片被改写（`TestFilterDoesNotPolluteSource` 失败）；
- 连续过滤结果互相污染（`TestSequentialFiltersStayIsolated` 失败）；
- 列表响应中按传感器分组统计与真实数据不一致。
