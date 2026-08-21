package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSensorStatusUnknownID404(t *testing.T) {
	ts := httptest.NewServer(newTestRouter())
	defer ts.Close()
	body := `{"id":"aq-999","status":"due"}`
	resp, err := http.Post(ts.URL+"/api/sensors/status", "application/json", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("want 404, got %d", resp.StatusCode)
	}
}

func TestSensorBusyStatus409(t *testing.T) {
	ts := httptest.NewServer(newTestRouter())
	defer ts.Close()
	body := `{"id":"aq-22","status":"in_progress"}`
	resp, err := http.Post(ts.URL+"/api/sensors/status", "application/json", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("first update want 200, got %d", resp.StatusCode)
	}
	resp, err = http.Post(ts.URL+"/api/sensors/status", "application/json", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("busy sensor want 409, got %d", resp.StatusCode)
	}
}

func TestChangeStatusDerivedFailureRollsBack(t *testing.T) {
	store := NewSensorStore()
	store.mu.Lock()
	store.sensors["aq-99"] = Sensor{ID: "aq-99", Location: "测试位", Gas: "CO", Status: "calibrated"}
	store.mu.Unlock()
	svc := NewSensorService(store)
	if _, err := svc.ChangeStatus("aq-99", "calibrated"); err == nil {
		t.Fatal("derived sync failure must be reported, not swallowed")
	}
	v, _ := store.Find("aq-99")
	if v.LastCalibratedAt != "" {
		t.Fatal("status must not be persisted when derived sync fails")
	}
}
