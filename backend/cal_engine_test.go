package main

import (
	"context"
	"testing"
)

func TestStatsAggregateNoPanic(t *testing.T) {
	engine := newCalibrationEngine()
	stats, err := engine.Aggregate(nil)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Total != 0 {
		t.Fatalf("want 0, got %d", stats.Total)
	}
	if stats.ByStatus == nil || stats.ByPriority == nil {
		t.Fatal("aggregate stats maps must be initialized")
	}
}

func TestEngineAggregateWithRecords(t *testing.T) {
	engine := newCalibrationEngine()
	items := []OpsRecord{
		{ID: "c1", SensorID: "aq-17", Status: OpsStatusActive, Priority: OpsPriorityNormal, Result: CalibrationResultPass, DriftPpm: 1.0},
		{ID: "c2", SensorID: "aq-22", Status: OpsStatusClosed, Priority: OpsPriorityHigh, Result: CalibrationResultFail, DriftPpm: 3.0},
	}
	stats, err := engine.Aggregate(items)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Total != 2 {
		t.Fatalf("want 2, got %d", stats.Total)
	}
	if stats.ByStatus[OpsStatusActive] != 1 {
		t.Fatal("active count wrong")
	}
}

func TestMetricsEmptyCollectorNoPanic(t *testing.T) {
	collector := newMetricsCollector()
	view := collector.View()
	metrics, ok := view.ForSensor("aq-99")
	if ok {
		t.Fatal("must not find unknown sensor")
	}
	if metrics != nil {
		t.Fatal("must return nil metrics for unknown sensor")
	}
}

func TestStatsEmptyNoPanic(t *testing.T) {
	store := newCalibrationStore(nil)
	sensors := NewSensorStore()
	svc := newCalibrationService(store, sensors)
	stats, err := svc.Stats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats.Total != 0 {
		t.Fatalf("want 0, got %d", stats.Total)
	}
	if stats.ByStatus == nil || stats.ByPriority == nil {
		t.Fatal("stats maps must be initialized")
	}
}

func TestForSensorUnknownReturnsFalse(t *testing.T) {
	collector := newMetricsCollector()
	collector.Observe(OpsRecord{ID: "x", SensorID: "aq-17", Result: CalibrationResultPass})
	metrics, ok := collector.ForSensor("aq-99")
	if ok || metrics != nil {
		t.Fatal("unknown sensor must return ok=false and nil metrics")
	}
}

func TestNilCollectorViewIsExplicitNil(t *testing.T) {
	var collector *MetricsCollector
	view := collector.View()
	if view != nil {
		t.Fatal("nil collector must yield an explicit nil view")
	}
}
