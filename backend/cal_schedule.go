package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

// ScheduleSuggestion 是建议排期条目。
type ScheduleSuggestion struct {
	SensorID     string      `json:"sensor_id"`
	Gas          string      `json:"gas"`
	ReferencePpm float64     `json:"reference_ppm"`
	Priority     OpsPriority `json:"priority"`
	Reason       string      `json:"reason"`
}

// CalibrationScheduler 根据传感器到期情况生成排期建议，并可自动创建记录。
type CalibrationScheduler struct {
	sensors *SensorStore
	svc     *CalibrationService
}

func newCalibrationScheduler(sensors *SensorStore, svc *CalibrationService) *CalibrationScheduler {
	return &CalibrationScheduler{sensors: sensors, svc: svc}
}

// Suggest 找出需要排期的传感器并生成建议。
func (sc *CalibrationScheduler) Suggest(ctx context.Context) ([]ScheduleSuggestion, error) {
	sensors := sc.sensors.List()
	out := make([]ScheduleSuggestion, 0, len(sensors))
	for _, sensor := range sensors {
		suggestion, err := sc.buildSuggestion(ctx, sensor)
		if err != nil {
			return nil, fmt.Errorf("build schedule suggestion: %w", err)
		}
		if suggestion != nil {
			out = append(out, *suggestion)
		}
	}
	return out, nil
}

func (sc *CalibrationScheduler) buildSuggestion(ctx context.Context, sensor Sensor) (*ScheduleSuggestion, error) {
	if sensor.Status != "due" {
		return nil, nil
	}
	if _, active := sc.svc.ActiveForSensor(ctx, sensor.ID); active {
		return nil, nil
	}
	priority := OpsPriorityNormal
	if sensor.ReferencePpm > 100 {
		priority = OpsPriorityHigh
	}
	return &ScheduleSuggestion{
		SensorID:     sensor.ID,
		Gas:          sensor.Gas,
		ReferencePpm: sensor.ReferencePpm,
		Priority:     priority,
		Reason:       "calibration due",
	}, nil
}

// Plan 为所有到期传感器自动创建校准记录。
func (sc *CalibrationScheduler) Plan(ctx context.Context, actor string) ([]OpsRecord, error) {
	suggestions, err := sc.Suggest(ctx)
	if err != nil {
		return nil, err
	}
	created := make([]OpsRecord, 0, len(suggestions))
	for _, suggestion := range suggestions {
		record, err := sc.svc.Create(ctx, CalibrationInput{
			SensorID:     suggestion.SensorID,
			Subject:      "auto scheduled calibration",
			Owner:        actor,
			Priority:     suggestion.Priority,
			Site:         "auto",
			TolerancePpm: 5.0,
		})
		if err != nil {
			return nil, fmt.Errorf("plan calibration for %s: %w", suggestion.SensorID, err)
		}
		created = append(created, record)
	}
	return created, nil
}

// PlanWithRetry 带退避重试地执行排程；遇到不可重试错误（不存在、冲突、取消）或耗尽 attempts 后停止。
func (sc *CalibrationScheduler) PlanWithRetry(ctx context.Context, actor string, attempts int) ([]OpsRecord, error) {
	var lastErr error
	for attempt := 1; attempts <= 0 || attempt <= attempts; attempt++ {
		records, err := sc.Plan(ctx, actor)
		if err == nil {
			return records, nil
		}
		lastErr = err
		// 不可重试的错误（传感器不存在、冲突、上下文取消）立即放弃，避免反复重试同一个必败请求。
		if !scheduleShouldRetry(err) {
			return nil, err
		}
		if err := opsDelay(ctx, opsBackoff(attempt)); err != nil {
			return nil, err
		}
	}
	return nil, lastErr
}

// scheduleShouldRetry 判断排程错误是否值得重试。
// 不存在（ErrSensorNotFound/ErrOpsNotFound）与冲突（ErrOpsConflict）属于永久性失败，
// 上下文取消/超时不应继续重试，否则会反复重试同一个必败请求。
func scheduleShouldRetry(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrSensorNotFound) || errors.Is(err, ErrOpsNotFound) {
		return false
	}
	if errors.Is(err, ErrOpsConflict) {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	return true
}

func calibrationsScheduleHandler(svc *CalibrationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		suggestions, err := svc.ScheduleSuggest(r.Context())
		if err != nil {
			opsJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		opsJSON(w, http.StatusOK, suggestions)
	}
}
