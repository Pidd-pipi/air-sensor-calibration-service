# BUG_REPRO

## Bug 是什么
导出报告吞错误：`writeAll` 循环内 `defer sink.Close()` 堆积，`BuildWithSink` 用命名返回值 + `defer sink.Commit()` 把业务错误覆盖吞掉，错误分支不关闭输出器，`Build` 与报告 handler 又把错误直接吞成成功——接口返回 200 但报告为空。

## 如何触发
- 报告输出器拒绝某一行（ID 为 `blocked` 的记录）时导出（可复现：`go test -count=1 -run '^TestReportSinkErrorNotSwallowed$' .`）。

## 错误信息
- `GET /api/calibrations/report` 返回 200 且报告为空；
- 日志出现 `ErrReportSinkBlocked`/`report sink rejects this line` 相关报错；
- 输出器被重复关闭（`TestReportSinkCloseCount` 失败）。
