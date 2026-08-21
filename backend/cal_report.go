package main

import "context"

// CalibrationReportBuilder 构建校准报告；资源（报告输出器）在所有路径上释放。
type CalibrationReportBuilder struct {
	store *CalibrationStore
	clock OpsClock
}

func newCalibrationReportBuilder(store *CalibrationStore, clock OpsClock) *CalibrationReportBuilder {
	return &CalibrationReportBuilder{store: store, clock: clock}
}

// Build 生成完整报告；无论成功失败都关闭输出器。
func (b *CalibrationReportBuilder) Build(ctx context.Context) (CalibrationReport, error) {
	sink := newInMemoryReportSink()
	report, err := b.BuildWithSink(ctx, sink)
	_ = sink.Close()
	if err != nil {
		return CalibrationReport{}, err
	}
	return report, nil
}

func (b *CalibrationReportBuilder) toLine(item OpsRecord) CalibrationReportLine {
	return CalibrationReportLine{
		ID:          item.ID,
		SensorID:    item.SensorID,
		Status:      item.Status,
		Result:      item.Result,
		DriftPpm:    item.DriftPpm,
		Owner:       item.Owner,
		CreatedAt:   item.CreatedAt,
		CompletedAt: item.CompletedAt,
	}
}
