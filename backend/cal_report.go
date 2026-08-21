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

// Build 生成完整报告；sink 在 BuildWithSink 中保证在所有路径上关闭。
func (b *CalibrationReportBuilder) Build(ctx context.Context) (CalibrationReport, error) {
	sink := newInMemoryReportSink()
	return b.BuildWithSink(ctx, sink)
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
