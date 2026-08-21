# BUG_REPRO

## Bug 是什么
统计/指标零值路径 panic：`newCalibrationStats` 漏初始化内部 map，`CalibrationEngine.Aggregate` 直接向 nil map 写入触发 `assignment to entry in nil map`；`MetricsCollector.View` 空数据返回 typed-nil 接口，未知传感器误报 `ok=true`。

## 如何触发
- 空数据时调用统计聚合（可复现：`go test -count=1 -run '^TestStatsAggregateNoPanic$' .`）；
- 空收集器调用 `View().ForSensor(...)`。

## 错误信息
```
panic: assignment to entry in nil map [recovered]
	panic: assignment to entry in nil map

goroutine 35 [running]:
testing.tRunner.func1.2(...)
	testing/testing.go:1632
panic(...)
	runtime/panic.go:785
air-sensor-calibration-service.(*CalibrationEngine).Aggregate(...)
	backend/cal_engine.go:51
```
