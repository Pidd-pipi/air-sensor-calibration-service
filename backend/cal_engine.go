package main

import "errors"

const (
	CalibrationResultPass = "pass"
	CalibrationResultFail = "fail"
	CalibrationResultNA   = "na"
)

var (
	ErrMeasurementOutOfRange = errors.New("measurement is out of accepted range")
	ErrMeasurementMissing    = errors.New("measurement value is missing")
)

// CalibrationEngine 负责测量值的校验、漂移计算与结果判定。
type CalibrationEngine struct{}

func newCalibrationEngine() *CalibrationEngine { return &CalibrationEngine{} }

func (e *CalibrationEngine) ValidateMeasurement(measured float64) error {
	if measured < 0 || measured > 1000 {
		return ErrMeasurementOutOfRange
	}
	return nil
}

func (e *CalibrationEngine) ComputeDrift(measured, reference float64) float64 {
	return measured - reference
}

func (e *CalibrationEngine) Judge(drift, tolerance float64) string {
	if tolerance <= 0 {
		return CalibrationResultNA
	}
	abs := drift
	if abs < 0 {
		abs = -abs
	}
	if abs <= tolerance {
		return CalibrationResultPass
	}
	return CalibrationResultFail
}

// Aggregate 把记录列表聚合为统计结果，内部必须使用已初始化 map。
func (e *CalibrationEngine) Aggregate(items []OpsRecord) (CalibrationStats, error) {
	stats := newCalibrationStats()
	for _, item := range items {
		stats.Total++
		stats.ByStatus[item.Status]++
		stats.ByPriority[item.Priority]++
		if opsStatusInProgress(item.Status) {
			stats.Active++
		}
		if item.Result != "" {
			stats.AvgDriftPpm += item.DriftPpm
		}
	}
	return stats, nil
}
