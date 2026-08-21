package main

import (
	"context"
	"time"
)

const opsOverdueWindow = 7 * 24 * time.Hour

// CalibrationStatsService 生成统计快照。
type CalibrationStatsService struct {
	store *CalibrationStore
	clock OpsClock
}

func newCalibrationStatsService(store *CalibrationStore) *CalibrationStatsService {
	return &CalibrationStatsService{store: store, clock: newOpsClock()}
}

// Snapshot 聚合统计；每次调用都构建全新的快照，调用方对返回值的任何修改
// 都不会影响存储或后续快照。按传感器去重读取索引，避免同一记录被重复计数。
func (svc *CalibrationStatsService) Snapshot(ctx context.Context) (CalibrationStats, error) {
	items, err := svc.store.List(ctx)
	if err != nil {
		return CalibrationStats{}, err
	}
	stats := newCalibrationStats()
	now := svc.clock.Now()
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		if seen[item.SensorID] {
			continue
		}
		seen[item.SensorID] = true
		bySensor, err := svc.store.ListBySensor(ctx, item.SensorID)
		if err != nil {
			return CalibrationStats{}, err
		}
		for _, rec := range bySensor {
			stats.Total++
			stats.ByStatus[rec.Status]++
			stats.ByPriority[rec.Priority]++
			if opsStatusInProgress(rec.Status) {
				stats.Active++
			}
			if !rec.Terminal() && opsRecordOlderThan(rec.CreatedAt, now, opsOverdueWindow) {
				stats.Overdue++
			}
			if rec.Result != "" {
				stats.AvgDriftPpm += rec.DriftPpm
			}
		}
	}
	return stats, nil
}

func opsRecordOlderThan(stamp string, now time.Time, window time.Duration) bool {
	parsed, err := opsParseStamp(stamp)
	if err != nil {
		return false
	}
	return now.Sub(parsed) > window
}
