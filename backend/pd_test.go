package main

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestPendingDebug(t *testing.T) {
	store := newCalibrationStore(seedReconcileRecords())
	sensors := NewSensorStore()
	svc := newCalibrationService(store, sensors)
	done := make(chan struct{})
	go func() {
		res := svc.Reconcile(context.Background(), []string{"c1", "c2", "c3"})
		fmt.Println("reconcile returned", len(res), "pending", svc.PendingFlags())
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		fmt.Println("RECONCILE HUNG; pending at 3s:", svc.PendingFlags())
	}
}
