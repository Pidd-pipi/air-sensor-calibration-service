package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func reportStoreWithBlocked() *CalibrationStore {
	return newCalibrationStore([]OpsRecord{
		{ID: "c1", SensorID: "aq-17", Owner: "o", Status: OpsStatusClosed, Priority: OpsPriorityNormal, Result: CalibrationResultPass, DriftPpm: 1, CompletedAt: "2026-08-22T00:00:00Z", Labels: map[string]string{"site": "s"}},
		{ID: "blocked", SensorID: "aq-22", Owner: "o", Status: OpsStatusActive, Priority: OpsPriorityNormal, Labels: map[string]string{"site": "s"}},
	})
}

func TestReportSinkErrorNotSwallowed(t *testing.T) {
	builder := newCalibrationReportBuilder(reportStoreWithBlocked(), newOpsClock())
	sink := newInMemoryReportSink()
	_, err := builder.BuildWithSink(context.Background(), sink)
	if err == nil {
		t.Fatal("blocked line must produce an error")
	}
	if !errors.Is(err, ErrReportSinkBlocked) {
		t.Fatalf("want blocked error, got %v", err)
	}
}

func TestReportSinkClosedAfterError(t *testing.T) {
	builder := newCalibrationReportBuilder(reportStoreWithBlocked(), newOpsClock())
	sink := newInMemoryReportSink()
	if _, err := builder.BuildWithSink(context.Background(), sink); err == nil {
		t.Fatal("want error")
	}
	if sink.Open() {
		t.Fatal("sink must be closed after error")
	}
}

func TestReportSinkCloseCount(t *testing.T) {
	store := newCalibrationStore([]OpsRecord{
		{ID: "c1", SensorID: "aq-17", Owner: "o", Status: OpsStatusClosed, Priority: OpsPriorityNormal, Result: CalibrationResultPass, DriftPpm: 1, CompletedAt: "2026-08-22T00:00:00Z", Labels: map[string]string{"site": "s"}},
		{ID: "c2", SensorID: "aq-22", Owner: "o", Status: OpsStatusClosed, Priority: OpsPriorityNormal, Result: CalibrationResultFail, DriftPpm: 3, CompletedAt: "2026-08-22T00:00:00Z", Labels: map[string]string{"site": "s"}},
		{ID: "c3", SensorID: "aq-31", Owner: "o", Status: OpsStatusActive, Priority: OpsPriorityNormal, Labels: map[string]string{"site": "s"}},
	})
	builder := newCalibrationReportBuilder(store, newOpsClock())
	sink := newInMemoryReportSink()
	if _, err := builder.BuildWithSink(context.Background(), sink); err != nil {
		t.Fatal(err)
	}
	if sink.CloseCount() != 1 {
		t.Fatalf("sink closed %d times, want 1 (no loop defer accumulation)", sink.CloseCount())
	}
}

func TestReportBuildPropagatesError(t *testing.T) {
	builder := newCalibrationReportBuilder(reportStoreWithBlocked(), newOpsClock())
	if _, err := builder.Build(context.Background()); err == nil {
		t.Fatal("Build must propagate sink errors")
	}
}

func TestReportHandlerPropagatesError(t *testing.T) {
	store := reportStoreWithBlocked()
	sensors := NewSensorStore()
	svc := newCalibrationService(store, sensors)
	ts := httptest.NewServer(NewRouter(NewSensorService(sensors), svc))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/api/calibrations/report")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		t.Fatal("report handler must not swallow sink errors")
	}
}
