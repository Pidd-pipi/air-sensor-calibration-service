package main

import (
	"context"
	"fmt"
	"sync"
	"testing"
)

func TestSensorRecordsReturnCopies(t *testing.T) {
	store := newCalibrationStore([]OpsRecord{
		{ID: "c1", SensorID: "aq-17", Owner: "o1", Priority: OpsPriorityNormal, Status: OpsStatusQueued, Labels: map[string]string{"site": "s1"}},
	})
	items, err := store.ListBySensor(context.Background(), "aq-17")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("want 1, got %d", len(items))
	}
	items[0].Labels["site"] = "mutated"
	again, _ := store.ListBySensor(context.Background(), "aq-17")
	if again[0].Labels["site"] != "s1" {
		t.Fatalf("store mutated by caller: %v", again[0].Labels)
	}
}

func TestActiveForSensorTracksLifecycle(t *testing.T) {
	store := newCalibrationStore([]OpsRecord{
		{ID: "c1", SensorID: "aq-17", Owner: "o1", Priority: OpsPriorityNormal, Status: OpsStatusQueued, Revision: 1, Labels: map[string]string{"site": "s1"}},
	})
	if _, ok := store.ActiveForSensor(context.Background(), "aq-17"); !ok {
		t.Fatal("want active record")
	}
	rec, _ := store.Get(context.Background(), "c1")
	rec.Status = OpsStatusClosed
	rec.CompletedAt = "2026-08-22T00:00:00Z"
	if _, err := store.Update(context.Background(), rec, 1); err != nil {
		t.Fatal(err)
	}
	if _, ok := store.ActiveForSensor(context.Background(), "aq-17"); ok {
		t.Fatal("closed record must not be active")
	}
}

func TestStatsConcurrentConsistent(t *testing.T) {
	store := newCalibrationStore(nil)
	sensors := NewSensorStore()
	svc := newCalibrationService(store, sensors)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < 20; j++ {
				_, _ = svc.Stats(context.Background())
			}
		}()
	}
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			<-start
			for j := 0; j < 20; j++ {
				_ = store.Put(context.Background(), OpsRecord{
					ID:       fmt.Sprintf("r-%d-%d", n, j),
					SensorID: "aq-17",
					Owner:    "o",
					Priority: OpsPriorityNormal,
					Status:   OpsStatusQueued,
					Labels:   map[string]string{"site": "s"},
				})
			}
		}(i)
	}
	close(start)
	wg.Wait()
	stats, err := svc.Stats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats.Total != 60 {
		t.Fatalf("stats total = %d, want 60", stats.Total)
	}
}

func TestActiveRecordReturnsCopies(t *testing.T) {
	store := newCalibrationStore([]OpsRecord{
		{ID: "c1", SensorID: "aq-17", Owner: "o1", Priority: OpsPriorityNormal, Status: OpsStatusQueued, Revision: 1, Labels: map[string]string{"site": "s1"}},
	})
	rec, ok := store.ActiveForSensor(context.Background(), "aq-17")
	if !ok {
		t.Fatal("want active record")
	}
	rec.Labels["site"] = "mutated"
	again, _ := store.ActiveForSensor(context.Background(), "aq-17")
	if again.Labels["site"] != "s1" {
		t.Fatalf("active record mutated by caller: %v", again.Labels)
	}
}

func TestStatsActiveCount(t *testing.T) {
	store := newCalibrationStore([]OpsRecord{
		{ID: "c1", SensorID: "aq-17", Owner: "o", Status: OpsStatusQueued, Priority: OpsPriorityNormal, Labels: map[string]string{"site": "s"}},
		{ID: "c2", SensorID: "aq-22", Owner: "o", Status: OpsStatusActive, Priority: OpsPriorityNormal, Labels: map[string]string{"site": "s"}},
		{ID: "c3", SensorID: "aq-31", Owner: "o", Status: OpsStatusPaused, Priority: OpsPriorityNormal, Labels: map[string]string{"site": "s"}},
		{ID: "c4", SensorID: "aq-17", Owner: "o", Status: OpsStatusReviewing, Priority: OpsPriorityNormal, Labels: map[string]string{"site": "s"}},
	})
	sensors := NewSensorStore()
	svc := newCalibrationService(store, sensors)
	stats, err := svc.Stats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats.Active != 4 {
		t.Fatalf("active count = %d, want 4 (queued/active/paused/reviewing)", stats.Active)
	}
}

func TestStatsSnapshotIsolated(t *testing.T) {
	store := newCalibrationStore([]OpsRecord{
		{ID: "c1", SensorID: "aq-17", Owner: "o", Status: OpsStatusClosed, Priority: OpsPriorityNormal, Result: CalibrationResultPass, CompletedAt: "2026-08-22T00:00:00Z", Labels: map[string]string{"site": "s"}},
	})
	sensors := NewSensorStore()
	svc := newCalibrationService(store, sensors)
	first, err := svc.Stats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	first.ByStatus[OpsStatusClosed] = 999
	second, err := svc.Stats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if second.ByStatus[OpsStatusClosed] != 1 {
		t.Fatalf("snapshots must be isolated from caller mutation, got %d", second.ByStatus[OpsStatusClosed])
	}
}
