# BUG_REPRO

## Bug 是什么
优雅关停失效：`requestTrackingMiddleware` 从不调用 `tracker.Begin()/End()`，`drainAndShutdown` 跳过在途请求排空、直接用 `context.Background()` 调 `Shutdown` 且不带截止时间，`main` 又忽略 `LoadConfig` 错误——服务重启时在途校准请求被直接掐断、状态未保存、日志无报错。

## 如何触发
- 服务重启/停服时存在在途校准请求（可复现：`go test -count=1 -run '^TestShutdownWaitsForInflight$' .`）。

## 错误信息
- 重启时在途请求被中断，校准状态未落库且无日志；
- `tracker.Inflight()` 恒为 0（跟踪器未接入）；
- 存在卡死请求时 `drainAndShutdown` 无截止时间，停服一直挂住（`TestDrainEnforcesDeadline` 超时失败）。
