# BUG_REPRO

## Bug 是什么
批量对账任务在遇到缺负责人的记录时挂死：`CalibrationBatch.Reconcile` 把 `wg.Add` 写在 goroutine 内部导致 `Wait` 提前通过并关闭通道，错误分支向无缓冲的 `errs` 通道阻塞发送、不产出结果；`OpsService.Flag` 成功后也不清理待处理队列。

## 如何触发
- 对账输入混入一条 `Owner` 为空的记录（可复现：`go test -count=1 -run '^TestReconcileErrorBranchCompletes$' .`）。

## 错误信息
- 对账接口一直不返回（worker 阻塞在 `errs <- ...`，`wg.Wait` 永不完成）；
- `-race` 下报 `sync: WaitGroup misuse` / `send on closed channel` panic；
- 对账完成后 `PendingFlags()` 残留不为 0。
