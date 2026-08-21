package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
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

// PlanWithRetry 带退避重试地执行排程；只对内部错误重试，业务错误立即返回。
func (sc *CalibrationScheduler) PlanWithRetry(ctx context.Context, actor string, attempts int) ([]OpsRecord, error) {
	var lastErr error
	for i := 1; i <= attempts; i++ {
		records, err := sc.Plan(ctx, actor)
		if err == nil {
			return records, nil
		}
		lastErr = err
		if !scheduleShouldRetry(err) {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(opsBackoff(i)):
		}
	}
	return nil, lastErr
}

// scheduleShouldRetry 判断排程错误是否值得重试：仅内部/未知错误可重试。
func scheduleShouldRetry(err error) bool {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	switch opsCode(err) {
	case "not_found", "conflict", "invalid", "transition", "policy":
		return false
	default:
		return true
	}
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
