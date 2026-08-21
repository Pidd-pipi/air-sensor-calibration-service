package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestOpsContextUsesParent(t *testing.T) {
	parent, cancel := context.WithCancel(context.Background())
	ctx, _ := opsContext(parent, time.Minute)
	cancel()
	select {
	case <-ctx.Done():
	case <-time.After(500 * time.Millisecond):
		t.Fatal("opsContext must propagate parent cancellation")
	}
}

func TestCompleteHandlerUsesRequestContext(t *testing.T) {
	store := newCalibrationStore(nil)
	sensors := NewSensorStore()
	svc := newCalibrationService(store, sensors)
	rec, err := svc.Create(context.Background(), CalibrationInput{SensorID: "aq-17", Subject: "x", Owner: "o", Priority: OpsPriorityNormal, Site: "s", TolerancePpm: 5})
	if err != nil {
		t.Fatal(err)
	}
	rec, err = svc.Transition(context.Background(), rec.ID, rec.Revision, OpsStatusActive, "o")
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouter(NewSensorService(sensors), svc)
	body := `{"measured_ppm":42,"expected_revision":2}`
	req := httptest.NewRequest("POST", "/api/calibrations/"+rec.ID+"/complete", bytes.NewBufferString(body))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req = req.WithContext(ctx)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code == http.StatusOK {
		t.Fatal("complete with canceled request context must fail")
	}
}

func TestTransitionHandlerUsesRequestContext(t *testing.T) {
	store := newCalibrationStore(nil)
	sensors := NewSensorStore()
	svc := newCalibrationService(store, sensors)
	rec, err := svc.Create(context.Background(), CalibrationInput{SensorID: "aq-17", Subject: "x", Owner: "o", Priority: OpsPriorityNormal, Site: "s", TolerancePpm: 5})
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouter(NewSensorService(sensors), svc)
	body := `{"target":"active","expected_revision":1}`
	req := httptest.NewRequest("POST", "/api/calibrations/"+rec.ID+"/transition", bytes.NewBufferString(body))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req = req.WithContext(ctx)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code == http.StatusOK {
		t.Fatal("transition with canceled request context must fail")
	}
}

func TestMiddlewareTimeoutContextPropagates(t *testing.T) {
	var gotDeadline bool
	handler := opsEnterpriseMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, ok := r.Context().Deadline()
		gotDeadline = ok
	}))
	req := httptest.NewRequest("GET", "/health", nil)
	handler.ServeHTTP(httptest.NewRecorder(), req)
	if !gotDeadline {
		t.Fatal("middleware must propagate a deadline context downstream")
	}
}
