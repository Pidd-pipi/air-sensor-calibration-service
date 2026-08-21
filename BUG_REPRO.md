# BUG_REPRO

## Bug 是什么
统计接口在并发刷新时崩溃或返回脏数据：`CalibrationStore.ListBySensor`/`ActiveForSensor` 读路径不加锁且返回内部浅拷贝引用（Labels 共享），`CalibrationStatsService.Snapshot` 把统计结果缓存到共享变量，并发读写索引触发 data race，严重时进程直接崩溃。

## 如何触发
- 统计接口刷新期间并发创建/关闭校准记录（可复现：`go test -race . -run '^TestStatsConcurrentConsistent$' -count=1`）。

## 错误信息
```
WARNING: DATA RACE
Write at 0x00c00007f1d0 by goroutine 13:
  runtime.mapaccess2_faststr()
      .../runtime/map_faststr.go:117
  air-sensor-calibration-service.(*CalibrationStore).Put()
      backend/cal_store.go:48
Previous read at 0x00c00007f1d0 by goroutine 10:
  runtime.evacuate_fast64()
      .../runtime/map_fast64.go:407
  air-sensor-calibration-service.(*CalibrationStore).ListBySensor()
      backend/cal_store.go:93
  air-sensor-calibration-service.(*CalibrationStatsService).Snapshot()
      backend/cal_stats.go:34
```
