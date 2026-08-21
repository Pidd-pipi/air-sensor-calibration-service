package main

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

func seedReconcileRecords() []OpsRecord {
	return []OpsRecord{
		{ID: "c1", SensorID: "aq-17", Owner: "owner-a", Status: OpsStatusActive, Priority: OpsPriorityNormal, Revision: 1, Labels: map[string]string{"site": "s"}},
		{ID: "c2", SensorID: "aq-22", Owner: "owner-b", Status: OpsStatusClosed, Priority: OpsPriorityHigh, Revision: 2, CompletedAt: "2026-08-22T00:00:00Z", Result: CalibrationResultPass, Labels: map[string]string{"site": "s"}},
		{ID: "c3", SensorID: "aq-31", Owner: "", Status: OpsStatusQueued, Priority: OpsPriorityLow, Revision: 1, Labels: map[string]string{"site": "s"}},
	}
}

func TestReconcileErrorBranchCompletes(t *testing.T) {
	store := newCalibrationStore(seedReconcileRecords())
	sensors := NewSensorStore()
	svc := newCalibrationService(store, sensors)
	start := make(chan struct{})
	done := make(chan []ReconcileResult, 2)
	for i := 0; i < 2; i++ {
		go func() {
			<-start
			done <- svc.Reconcile(context.Background(), []string{"c1", "c2", "c3"})
		}()
	}
	close(start)
	for i := 0; i < 2; i++ {
		select {
		case results := <-done:
			if len(results) != 3 {
				t.Fatalf("want 3 results, got %d", len(results))
			}
			for _, res := range results {
				if res.RecordID == "c3" && res.OK {
					t.Fatalf("c3 must fail")
				}
				if res.RecordID != "c3" && !res.OK {
					t.Fatalf("%s must pass: %s", res.RecordID, res.Issue)
				}
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("reconcile hung on error branch")
		}
	}
}

func TestReconcileHandlesEveryRecord(t *testing.T) {
	store := newCalibrationStore(seedReconcileRecords())
	sensors := NewSensorStore()
	svc := newCalibrationService(store, sensors)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results := svc.Reconcile(context.Background(), []string{"c1", "c2", "c3"})
			if len(results) != 3 {
				t.Errorf("want 3 results, got %d", len(results))
			}
		}()
	}
	close(start)
	wg.Wait()
}

func TestReconcilePendingFlagsClean(t *testing.T) {
	store := newCalibrationStore(seedReconcileRecords())
	sensors := NewSensorStore()
	svc := newCalibrationService(store, sensors)
	svc.Reconcile(context.Background(), []string{"c1", "c2", "c3"})
	if svc.PendingFlags() != 0 {
		t.Fatalf("pending flags must be cleaned after reconcile, got %d", svc.PendingFlags())
	}
}

func TestFlagCleansPendingQueue(t *testing.T) {
	ops := newOpsService()
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			<-start
			if _, err := ops.Flag(context.Background(), fmt.Sprintf("c%d", n), "missing owner"); err != nil {
				t.Errorf("flag %d: %v", n, err)
			}
		}(i)
	}
	close(start)
	wg.Wait()
	if ops.PendingCount() != 0 {
		t.Fatalf("pending must be cleaned after successful flags, got %d", ops.PendingCount())
	}
}
