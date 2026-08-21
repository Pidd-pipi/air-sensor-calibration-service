package main

import (
	"encoding/json"
	"net/http"
)

// calibrationsListHandler 返回校准记录列表；过滤基于原始快照，避免污染源数据。
func calibrationsListHandler(svc *CalibrationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := ParseCalibrationQuery(r)
		items, err := svc.ListAll(r.Context())
		if err != nil {
			opsJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		matched := q.Filter(items)
		q = calibrationQueryDefaults(q)
		start, end := opsBounds(len(matched), q.Page, q.PageSize)
		pageItems := append([]OpsRecord(nil), matched[start:end]...)
		// by_sensor 反映完整原始快照（items），而非过滤结果，避免过滤把源切片截断后统计失真。
		bySensor := groupCalibrationsBySensor(items)
		opsJSON(w, http.StatusOK, map[string]any{
			"items":     pageItems,
			"total":     len(matched),
			"page":      q.Page,
			"page_size": q.PageSize,
			"by_sensor": bySensor,
		})
	}
}

func calibrationsCreateHandler(svc *CalibrationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input CalibrationInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			opsJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid calibration JSON"})
			return
		}
		input.Owner = opsActorFromRequest(r)
		record, err := svc.Create(r.Context(), input)
		if err != nil {
			opsJSON(w, calibrationErrorStatus(err), map[string]string{"error": err.Error()})
			return
		}
		opsJSON(w, http.StatusCreated, record)
	}
}

// groupCalibrationsBySensor 统计每个传感器的记录数。
func groupCalibrationsBySensor(items []OpsRecord) map[string]int {
	out := make(map[string]int, len(items))
	for _, item := range items {
		out[item.SensorID]++
	}
	return out
}
