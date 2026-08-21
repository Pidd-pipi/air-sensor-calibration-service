package main

import (
	"context"
	"testing"
)

func TestMeasureEntersReviewingAndClosable(t *testing.T) {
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
	rec, err = svc.Complete(context.Background(), rec.ID, rec.Revision, 42.0, "o")
	if err != nil {
		t.Fatal(err)
	}
	if rec.Status != OpsStatusReviewing {
		t.Fatalf("complete must enter reviewing, got %s", rec.Status)
	}
	closed, err := svc.Transition(context.Background(), rec.ID, rec.Revision, OpsStatusClosed, "o")
	if err != nil {
		t.Fatalf("reviewing must transition to closed: %v", err)
	}
	if closed.Status != OpsStatusClosed {
		t.Fatalf("want closed, got %s", closed.Status)
	}
}

func TestInProgressSearchIncludesReviewing(t *testing.T) {
	store := newCalibrationStore([]OpsRecord{
		{ID: "cr", SensorID: "aq-17", Owner: "o", Status: OpsStatusReviewing, Priority: OpsPriorityNormal, Revision: 1, Labels: map[string]string{"site": "s"}},
	})
	sensors := NewSensorStore()
	svc := newCalibrationService(store, sensors)
	page, err := svc.Search(context.Background(), CalibrationQuery{Status: OpsStatusActive})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 {
		t.Fatalf("active search must include reviewing records, total=%d", page.Total)
	}
}

func TestReviewingStateValidAndInProgress(t *testing.T) {
	if !opsStatusValid(OpsStatusReviewing) {
		t.Fatal("reviewing must be a valid status")
	}
	if opsStatusTerminal(OpsStatusReviewing) {
		t.Fatal("reviewing is not terminal")
	}
	if !opsStatusInProgress(OpsStatusReviewing) {
		t.Fatal("reviewing counts as in-progress")
	}
}
