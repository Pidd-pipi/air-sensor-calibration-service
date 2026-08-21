package main

import (
	"context"
	"encoding/json"
	"net/http"
)

func calibrationsDetailHandler(svc *CalibrationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		record, err := svc.Get(r.Context(), r.PathValue("id"))
		if err != nil {
			opsJSON(w, calibrationErrorStatus(err), map[string]string{"error": err.Error()})
			return
		}
		opsJSON(w, http.StatusOK, record)
	}
}

func calibrationsTransitionHandler(svc *CalibrationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Target   OpsStatus `json:"target"`
			Expected int       `json:"expected_revision"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			opsJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid transition JSON"})
			return
		}
		record, err := svc.Transition(context.Background(), r.PathValue("id"), req.Expected, req.Target, opsActorFromRequest(r))
		if err != nil {
			opsJSON(w, calibrationErrorStatus(err), map[string]string{"error": err.Error()})
			return
		}
		opsJSON(w, http.StatusOK, record)
	}
}

func calibrationsCompleteHandler(svc *CalibrationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			MeasuredPpm float64 `json:"measured_ppm"`
			Expected    int     `json:"expected_revision"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			opsJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid complete JSON"})
			return
		}
		record, err := svc.Complete(context.Background(), r.PathValue("id"), req.Expected, req.MeasuredPpm, opsActorFromRequest(r))
		if err != nil {
			opsJSON(w, calibrationErrorStatus(err), map[string]string{"error": err.Error()})
			return
		}
		opsJSON(w, http.StatusOK, record)
	}
}

func calibrationsAuditHandler(svc *CalibrationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		events := svc.Audit(r.PathValue("id"))
		opsJSON(w, http.StatusOK, events)
	}
}
