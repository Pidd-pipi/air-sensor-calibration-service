package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

type statusRequest struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

func isSensorNotFound(err error) bool { return errors.Is(err, ErrSensorNotFound) }
func isSensorBusy(err error) bool     { return errors.Is(err, ErrSensorBusy) }

type api struct {
	sensors      *SensorService
	calibrations *CalibrationService
}

func NewRouter(sensors *SensorService, calibrations *CalibrationService) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /api/sensors", func(w http.ResponseWriter, r *http.Request) {
		opsJSON(w, http.StatusOK, sensors.Sensors())
	})
	mux.HandleFunc("POST /api/sensors/status", func(w http.ResponseWriter, r *http.Request) {
		var req statusRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.ID) == "" {
			opsJSON(w, http.StatusBadRequest, map[string]string{"error": "id and status JSON are required"})
			return
		}
		sensor, err := sensors.ChangeStatus(req.ID, req.Status)
		switch {
		case isSensorNotFound(err):
			opsJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		case isSensorBusy(err):
			opsJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		case errors.Is(err, ErrSensorDerived):
			// 状态与派生字段不自洽，视为冲突而非客户端输入错误。
			opsJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		case err != nil:
			opsJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		default:
			opsJSON(w, http.StatusOK, sensor)
		}
	})

	mux.HandleFunc("GET /api/calibrations", calibrationsListHandler(calibrations))
	mux.HandleFunc("POST /api/calibrations", calibrationsCreateHandler(calibrations))
	mux.HandleFunc("GET /api/calibrations/stats", calibrationsStatsHandler(calibrations))
	mux.HandleFunc("GET /api/calibrations/report", calibrationsReportHandler(calibrations))
	mux.HandleFunc("POST /api/calibrations/reconcile", calibrationsReconcileHandler(calibrations))
	mux.HandleFunc("GET /api/calibrations/schedule", calibrationsScheduleHandler(calibrations))
	mux.HandleFunc("GET /api/calibrations/{id}", calibrationsDetailHandler(calibrations))
	mux.HandleFunc("GET /api/calibrations/{id}/audit", calibrationsAuditHandler(calibrations))
	mux.HandleFunc("POST /api/calibrations/{id}/transition", calibrationsTransitionHandler(calibrations))
	mux.HandleFunc("POST /api/calibrations/{id}/complete", calibrationsCompleteHandler(calibrations))
	return withStatic(mux)
}
