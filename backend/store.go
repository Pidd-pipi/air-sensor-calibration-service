package main

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"
)

var (
	ErrSensorNotFound = errors.New("sensor not found")
	ErrSensorBusy     = errors.New("sensor is already being calibrated")
	ErrSensorDerived  = errors.New("sensor derived state is stale")
)

const sensorCalibrationWindow = 90 * 24 * time.Hour

// SensorStore 保存传感器台账，派生字段（下次校准时间、最近校准时间）随状态同步。
type SensorStore struct {
	mu      sync.RWMutex
	sensors map[string]Sensor
}

func NewSensorStore() *SensorStore {
	return &SensorStore{sensors: map[string]Sensor{
		"aq-17": {ID: "aq-17", Location: "一号实验棚", Gas: "NO2", OffsetPpm: 1.8, ReferencePpm: 42.0, Status: "calibrated"},
		"aq-22": {ID: "aq-22", Location: "物流门岗", Gas: "PM2.5", OffsetPpm: 4.6, ReferencePpm: 18.5, Status: "due"},
		"aq-31": {ID: "aq-31", Location: "原料仓", Gas: "O3", OffsetPpm: 0.6, ReferencePpm: 120.0, Status: "due"},
	}}
}

func (s *SensorStore) List() []Sensor {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Sensor, 0, len(s.sensors))
	for _, v := range s.sensors {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *SensorStore) Find(id string) (Sensor, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.sensors[id]
	if !ok {
		return Sensor{}, ErrSensorNotFound
	}
	return v, nil
}

// UpdateStatus 更新传感器状态并同步派生字段；失败时状态不落盘。
func (s *SensorStore) UpdateStatus(id, status string) (Sensor, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.sensors[id]
	if !ok {
		return Sensor{}, ErrSensorNotFound
	}
	if status == "in_progress" && v.Status == "in_progress" {
		return Sensor{}, ErrSensorBusy
	}
	v.Status = status
	if err := syncSensorDerivedLocked(&v, time.Now().UTC()); err != nil {
		// 派生字段同步失败说明状态不自洽，必须回滚——不写回，状态不落盘。
		return Sensor{}, err
	}
	s.sensors[id] = v
	return v, nil
}

// ApplyDrift 把校准结果写回传感器偏移并置为已校准。
func (s *SensorStore) ApplyDrift(ctx context.Context, id string, drift float64, result string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.sensors[id]
	if !ok {
		return ErrSensorNotFound
	}
	if result == "" {
		return nil
	}
	v.OffsetPpm = drift
	v.Status = "calibrated"
	v.LastCalibratedAt = time.Now().UTC().Format(time.RFC3339Nano)
	v.NextDueAt = time.Now().UTC().Add(sensorCalibrationWindow).Format(time.RFC3339Nano)
	s.sensors[id] = v
	return nil
}

// syncSensorDerivedLocked 根据状态同步派生字段；调用方必须持有写锁。
func syncSensorDerivedLocked(v *Sensor, now time.Time) error {
	if v == nil {
		return ErrSensorDerived
	}
	switch v.Status {
	case "calibrated":
		if v.LastCalibratedAt == "" {
			return ErrSensorDerived
		}
	case "due":
		if v.NextDueAt == "" {
			v.NextDueAt = now.Add(sensorCalibrationWindow).Format(time.RFC3339Nano)
		}
	case "in_progress":
		if v.NextDueAt == "" {
			v.NextDueAt = now.Add(sensorCalibrationWindow).Format(time.RFC3339Nano)
		}
	default:
		return ErrSensorDerived
	}
	return nil
}
