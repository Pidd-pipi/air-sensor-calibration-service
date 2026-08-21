package main

import (
	"context"
	"sort"
	"sync"
)

// CalibrationStore 维护校准记录及传感器维度索引。所有读取必须深拷贝，
// 所有写路径必须持有写锁并同步维护索引，避免索引与记录失配。
type CalibrationStore struct {
	mu             sync.RWMutex
	records        map[string]OpsRecord
	bySensor       map[string][]string
	activeBySensor map[string]string
}

func newCalibrationStore(seed []OpsRecord) *CalibrationStore {
	s := &CalibrationStore{
		records:        map[string]OpsRecord{},
		bySensor:       map[string][]string{},
		activeBySensor: map[string]string{},
	}
	for _, item := range seed {
		item = normalizeOpsRecord(item)
		s.records[item.ID] = item
		s.bySensor[item.SensorID] = append(s.bySensor[item.SensorID], item.ID)
		if !item.Terminal() {
			s.activeBySensor[item.SensorID] = item.ID
		}
	}
	return s
}

func (s *CalibrationStore) Put(ctx context.Context, record OpsRecord) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.records[record.ID]; ok {
		return ErrOpsConflict
	}
	record = normalizeOpsRecord(record)
	s.records[record.ID] = record
	s.bySensor[record.SensorID] = append(s.bySensor[record.SensorID], record.ID)
	if !record.Terminal() {
		s.activeBySensor[record.SensorID] = record.ID
	}
	return nil
}

func (s *CalibrationStore) Get(ctx context.Context, id string) (OpsRecord, error) {
	select {
	case <-ctx.Done():
		return OpsRecord{}, ctx.Err()
	default:
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.records[id]
	if !ok {
		return OpsRecord{}, ErrOpsNotFound
	}
	return item.Clone(), nil
}

func (s *CalibrationStore) List(ctx context.Context) ([]OpsRecord, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]OpsRecord, 0, len(s.records))
	for _, item := range s.records {
		out = append(out, item.Clone())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// ListBySensor 返回某传感器下全部校准记录的深拷贝。
func (s *CalibrationStore) ListBySensor(ctx context.Context, sensorID string) ([]OpsRecord, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := s.bySensor[sensorID]
	out := make([]OpsRecord, 0, len(ids))
	for _, id := range ids {
		if item, ok := s.records[id]; ok {
			out = append(out, item.Clone())
		}
	}
	return out, nil
}

// ActiveForSensor 返回某传感器当前未关闭的校准记录。
func (s *CalibrationStore) ActiveForSensor(ctx context.Context, sensorID string) (OpsRecord, bool) {
	select {
	case <-ctx.Done():
		return OpsRecord{}, false
	default:
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.activeBySensor[sensorID]
	if !ok {
		return OpsRecord{}, false
	}
	item, ok := s.records[id]
	if !ok {
		return OpsRecord{}, false
	}
	return item.Clone(), true
}

// Update 以乐观锁方式更新记录，并在状态进入终态时清理活跃索引。
// 返回更新后的记录（含最新修订号）。
func (s *CalibrationStore) Update(ctx context.Context, item OpsRecord, expected int) (OpsRecord, error) {
	select {
	case <-ctx.Done():
		return OpsRecord{}, ctx.Err()
	default:
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.records[item.ID]
	if !ok {
		return OpsRecord{}, ErrOpsNotFound
	}
	if expected > 0 && current.Revision != expected {
		return OpsRecord{}, ErrOpsConflict
	}
	item.Revision = current.Revision + 1
	item.UpdatedAt = timeNowOps()
	updated := item.Clone()
	s.records[item.ID] = updated
	if !item.Terminal() {
		s.activeBySensor[item.SensorID] = item.ID
	} else {
		delete(s.activeBySensor, item.SensorID)
	}
	return updated, nil
}

func (s *CalibrationStore) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.records)
}
