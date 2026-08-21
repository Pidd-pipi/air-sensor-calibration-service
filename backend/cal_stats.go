package main

import (
	"context"
	"time"
)

const opsOverdueWindow = 7 * 24 * time.Hour

// CalibrationStatsService 负责生成统计快照。每次调用基于单一一致快照聚合，
// 不缓存、不共享可变引用，保证并发读写下结果一致。
type CalibrationStatsService struct {
	store *CalibrationStore
	clock OpsClock
}

func newCalibrationStatsService(store *CalibrationStore) *CalibrationStatsService {
	return &CalibrationStatsService{store: store, clock: newOpsClock()}
}

func (svc *CalibrationStatsService) Snapshot(ctx context.Context) (CalibrationStats, error) {
	items, err := svc.store.List(ctx)
	if err != nil {
		return CalibrationStats{}, err
	}
	stats := newCalibrationStats()
	now := svc.clock.Now()
	var driftSum float64
	var driftCount int
	for _, item := range items {
		stats.Total++
		stats.ByStatus[item.Status]++
		stats.ByPriority[item.Priority]++
		if opsStatusInProgress(item.Status) {
			stats.Active++
		}
		if !item.Terminal() && opsRecordOlderThan(item.CreatedAt, now, opsOverdueWindow) {
			stats.Overdue++
		}
		if item.Result != "" {
			driftSum += item.DriftPpm
			driftCount++
		}
	}
	if driftCount > 0 {
		stats.AvgDriftPpm = driftSum / float64(driftCount)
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
