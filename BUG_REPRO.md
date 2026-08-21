# BUG_REPRO

## Bug 是什么
请求取消/超时完全失效：`calibrationsCompleteHandler`/`calibrationsTransitionHandler` 向下传 `context.Background()`，`opsContext` 不接父 ctx，`opsEnterpriseMiddleware` 不派生带截止时间的上下文，客户端取消后完成/流转流程仍在执行。

## 如何触发
- 完成或流转校准记录时取消请求（可复现：`go test -count=1 -run '^TestCompleteHandlerUsesRequestContext$' .`）。

## 错误信息
- 请求取消后服务仍在处理，接口偶发无响应；
- `opsContext` 继承不到父取消（`TestOpsContextUsesParent` 超时失败）；
- 中间件下发的请求没有 deadline（`TestMiddlewareTimeoutContextPropagates` 失败）。
