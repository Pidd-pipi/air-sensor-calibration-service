# BUG_REPRO

## Bug 是什么
传感器状态更新吞错：`SensorStore.UpdateStatus` 忽略派生字段同步错误照样落盘，`SensorService.ChangeStatus` 用 `%v` 包装丢掉 `ErrSensorNotFound` 错误链，`isSensorNotFound` 用直接相等判断——不存在的传感器返回 400（应 404）、忙碌状态丢失 409，状态更新假成功。

## 如何触发
- 更新一台派生字段不一致的传感器状态（可复现：`go test -count=1 -run '^TestChangeStatusDerivedFailureRollsBack$' .`）；
- 请求不存在的传感器 id。

## 错误信息
- `POST /api/sensors/status` 对不存在传感器返回 `400 {"error":"update sensor status: sensor not found"}`（应为 404）；
- 已在校准的传感器重复置 `in_progress` 返回 400 而非 409；
- 派生同步失败时接口仍返回成功。
