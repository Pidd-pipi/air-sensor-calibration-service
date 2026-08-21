# BUG_REPRO

## Bug 是什么
创建校准记录时错误分类失效：`ValidateCalibrationInput` 用 `%v` 包装传感器查询错误丢掉错误链，`opsCode` 用直接相等判断导致 `errors.Is` 失效，不存在的传感器被误判成内部错误返回 500（应 404）、冲突也返回 500（应 409）；排程 `PlanWithRetry` 对 4xx 无限重试且忽略 ctx 取消。

## 如何触发
- 用不存在的 `sensor_id` 调 `POST /api/calibrations`；
- 对已有活跃记录的传感器再次创建。

## 错误信息
- `POST /api/calibrations` 返回 `500 {"error":"sensor lookup failed: sensor not found"}`（应为 404）；
- 排程日志里同一请求反复重试。
