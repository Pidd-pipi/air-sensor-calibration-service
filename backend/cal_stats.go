package main

import (
	"context"
	"time"
)

const opsOverdueWindow = 7 * 24 * time.Hour

var statsCache CalibrationStats

// CalibrationStatsService 生成统计快照。
type CalibrationStatsService struct {
	store *CalibrationStore
	clock OpsClock
}

func newCalibrationStatsService(store *CalibrationStore) *CalibrationStatsService {
	return &CalibrationStatsService{store: store, clock: newOpsClock()}
}

// Snapshot 聚合统计；按传感器逐条读取索引，并把结果缓存共享给调用方。
func (svc *CalibrationStatsService) Snapshot(ctx context.Context) (CalibrationStats, error) {
	items, err := svc.store.List(ctx)
	if err != nil {
		return CalibrationStats{}, err
	}
	stats := statsCache
	now := svc.clock.Now()
	for _, item := range items {
		bySensor, err := svc.store.ListBySensor(ctx, item.SensorID)
		if err != nil {
			return CalibrationStats{}, err
		}
		for _, rec := range bySensor {
			stats.Total++
			stats.ByStatus[rec.Status]++
			stats.ByPriority[rec.Priority]++
			if rec.Status == OpsStatusActive {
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
