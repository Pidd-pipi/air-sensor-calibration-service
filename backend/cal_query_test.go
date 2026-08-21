package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func makeQueryRecords() []OpsRecord {
	return []OpsRecord{
		{ID: "c1", SensorID: "aq-17", Owner: "o1", Status: OpsStatusActive, Priority: OpsPriorityNormal, Labels: map[string]string{"site": "s"}},
		{ID: "c2", SensorID: "aq-22", Owner: "o2", Status: OpsStatusClosed, Priority: OpsPriorityHigh, Labels: map[string]string{"site": "s"}},
		{ID: "c3", SensorID: "aq-31", Owner: "o1", Status: OpsStatusQueued, Priority: OpsPriorityLow, Labels: map[string]string{"site": "s"}},
		{ID: "c4", SensorID: "aq-17", Owner: "o3", Status: OpsStatusPaused, Priority: OpsPriorityNormal, Labels: map[string]string{"site": "s"}},
	}
}

func TestFilterDoesNotPolluteSource(t *testing.T) {
	items := makeQueryRecords()
	source := append([]OpsRecord(nil), items...)
	got := (CalibrationQuery{Status: OpsStatusClosed}).Filter(items)
	if len(got) != 1 || got[0].ID != "c2" {
		t.Fatalf("filter result wrong: %+v", got)
	}
	if !reflect.DeepEqual(items, source) {
		t.Fatal("filter polluted the source slice")
	}
}

func TestSequentialFiltersStayIsolated(t *testing.T) {
	items := makeQueryRecords()
	active := (CalibrationQuery{Status: OpsStatusActive}).Filter(items)
	closed := (CalibrationQuery{Status: OpsStatusClosed}).Filter(items)
	if len(active) != 1 || active[0].ID != "c1" {
		t.Fatalf("active wrong: %+v", active)
	}
	if len(closed) != 1 || closed[0].ID != "c2" {
		t.Fatalf("closed wrong: %+v", closed)
	}
	owner := (CalibrationQuery{}).FilterByOwner(items, "o1")
	if len(owner) != 2 {
		t.Fatalf("owner filter wrong: %+v", owner)
	}
}

func TestListBySensorGroupingUsesCleanSource(t *testing.T) {
	store := newCalibrationStore([]OpsRecord{
		{ID: "c1", SensorID: "aq-17", Owner: "o1", Status: OpsStatusActive, Priority: OpsPriorityNormal, Labels: map[string]string{"site": "s"}},
		{ID: "c2", SensorID: "aq-22", Owner: "o2", Status: OpsStatusClosed, Priority: OpsPriorityHigh, Labels: map[string]string{"site": "s"}},
		{ID: "c3", SensorID: "aq-17", Owner: "o1", Status: OpsStatusQueued, Priority: OpsPriorityLow, Labels: map[string]string{"site": "s"}},
	})
	sensors := NewSensorStore()
	svc := newCalibrationService(store, sensors)
	ts := httptest.NewServer(NewRouter(NewSensorService(sensors), svc))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/api/calibrations?status=closed")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body struct {
		Items    []OpsRecord    `json:"items"`
		Total    int            `json:"total"`
		BySensor map[string]int `json:"by_sensor"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Total != 1 {
		t.Fatalf("want 1 closed, got %d", body.Total)
	}
	if body.BySensor["aq-17"] != 2 {
		t.Fatalf("by_sensor must reflect full store, got %v", body.BySensor)
	}
}

func TestFilterByOwnerDoesNotPolluteSource(t *testing.T) {
	items := makeQueryRecords()
	source := append([]OpsRecord(nil), items...)
	_ = (CalibrationQuery{}).FilterByOwner(items, "o1")
	if !reflect.DeepEqual(items, source) {
		t.Fatal("filter by owner polluted the source slice")
	}
}

func TestOpsFilterDoesNotPolluteSource(t *testing.T) {
	items := makeQueryRecords()
	source := append([]OpsRecord(nil), items...)
	_ = opsFilter(items, func(r OpsRecord) bool { return r.Owner == "o1" })
	if !reflect.DeepEqual(items, source) {
		t.Fatal("opsFilter polluted the source slice")
	}
}
