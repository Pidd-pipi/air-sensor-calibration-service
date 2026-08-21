package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCreateMissingSensor404(t *testing.T) {
	ts := httptest.NewServer(newTestRouter())
	defer ts.Close()
	body := `{"sensor_id":"aq-999","subject":"x","priority":"normal","tolerance_ppm":5,"site":"s"}`
	resp, err := http.Post(ts.URL+"/api/calibrations", "application/json", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("want 404, got %d", resp.StatusCode)
	}
}

func TestCreateConflictHTTP409(t *testing.T) {
	store := newCalibrationStore(nil)
	sensors := NewSensorStore()
	svc := newCalibrationService(store, sensors)
	if _, err := svc.Create(context.Background(), CalibrationInput{SensorID: "aq-17", Subject: "first", Owner: "o", Priority: OpsPriorityNormal, Site: "s", TolerancePpm: 5}); err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(NewRouter(NewSensorService(sensors), svc))
	defer ts.Close()
	body := `{"sensor_id":"aq-17","subject":"second","priority":"normal","tolerance_ppm":5,"site":"s"}`
	resp, err := http.Post(ts.URL+"/api/calibrations", "application/json", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("want 409, got %d", resp.StatusCode)
	}
}

var errBoom = errors.New("boom")

func TestScheduleRetryClassification(t *testing.T) {
	if scheduleShouldRetry(ErrSensorNotFound) {
		t.Fatal("not-found must not retry")
	}
	if scheduleShouldRetry(fmt.Errorf("wrapped: %w", ErrSensorNotFound)) {
		t.Fatal("wrapped not-found must not retry")
	}
	if scheduleShouldRetry(ErrOpsConflict) {
		t.Fatal("conflict must not retry")
	}
	if !scheduleShouldRetry(fmt.Errorf("boom: %w", errBoom)) {
		t.Fatal("internal error should retry")
	}
}

func TestPlanRetryStopsOnCancel(t *testing.T) {
	sensors := NewSensorStore()
	store := newCalibrationStore(nil)
	svc := newCalibrationService(store, sensors)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan error, 1)
	go func() {
		_, err := newCalibrationScheduler(sensors, svc).PlanWithRetry(ctx, "o", 5)
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("canceled context must abort plan retry")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("plan retry must stop promptly on cancel")
	}
}
