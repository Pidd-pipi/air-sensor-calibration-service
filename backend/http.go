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
		if isSensorNotFound(err) {
			opsJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		if errors.Is(err, ErrSensorBusy) {
			opsJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			opsJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		opsJSON(w, http.StatusOK, sensor)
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
