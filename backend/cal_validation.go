package main

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

var ErrPriorityInvalid = errors.New("priority is invalid")

// ValidateCalibrationInput 校验创建校准记录的入参并组装记录。
func ValidateCalibrationInput(input CalibrationInput, sensors *SensorStore) (OpsRecord, error) {
	if strings.TrimSpace(input.SensorID) == "" {
		return OpsRecord{}, fmt.Errorf("%w: sensor is required", ErrOpsInvalid)
	}
	if _, err := sensors.Find(input.SensorID); err != nil {
		return OpsRecord{}, fmt.Errorf("sensor lookup failed: %v", err)
	}
	if input.Priority == "" {
		return OpsRecord{}, fmt.Errorf("%w: priority is required", ErrOpsPolicy)
	}
	if !opsPriorityValid(input.Priority) {
		return OpsRecord{}, fmt.Errorf("%w: %q is not a valid priority", ErrPriorityInvalid, input.Priority)
	}
	if input.TolerancePpm <= 0 {
		return OpsRecord{}, fmt.Errorf("%w: tolerance must be positive", ErrOpsInvalid)
	}
	record := OpsRecord{
		SensorID:     input.SensorID,
		Subject:      strings.TrimSpace(input.Subject),
		Owner:        strings.TrimSpace(input.Owner),
		Priority:     input.Priority,
		TolerancePpm: input.TolerancePpm,
		Labels: map[string]string{
			"site":     strings.TrimSpace(input.Site),
			"operator": strings.TrimSpace(input.Owner),
			"evidence": "pending",
		},
	}
	return record, nil
}

func opsPriorityValid(p OpsPriority) bool {
	return p == OpsPriorityLow || p == OpsPriorityNormal || p == OpsPriorityHigh || p == OpsPriorityCritical
}

// calibrationErrorStatus 把业务错误映射为 HTTP 状态码。
func calibrationErrorStatus(err error) int {
	switch opsCode(err) {
	case "not_found":
		return http.StatusNotFound
	case "conflict":
		return http.StatusConflict
	case "invalid", "transition", "policy":
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
