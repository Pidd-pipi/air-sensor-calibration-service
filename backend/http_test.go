package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestRouter() http.Handler {
	sensorStore := NewSensorStore()
	calStore := newCalibrationStore(nil)
	sensors := NewSensorService(sensorStore)
	calibrations := newCalibrationService(calStore, sensorStore)
	return NewRouter(sensors, calibrations)
}

func TestHTTPWorkflow(t *testing.T) {
	ts := httptest.NewServer(newTestRouter())
	defer ts.Close()
	for _, path := range []string{"/health", "/api/sensors", "/api/calibrations", "/", "/app.js"} {
		resp, err := http.Get(ts.URL + path)
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s status=%v err=%v", path, resp.StatusCode, err)
		}
		resp.Body.Close()
	}
	for _, tc := range []struct {
		body string
		want int
	}{{`{"id":"aq-22","status":"in_progress"}`, 200}, {`{"id":"aq-22","status":"broken"}`, 400}, {`{"id":"aq-x","status":"due"}`, 404}} {
		resp, err := http.Post(ts.URL+"/api/sensors/status", "application/json", bytes.NewBufferString(tc.body))
		if err != nil || resp.StatusCode != tc.want {
			t.Fatalf("POST status=%v want=%v err=%v", resp.StatusCode, tc.want, err)
		}
		resp.Body.Close()
	}
}
