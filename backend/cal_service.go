package main

import (
	"context"
	"fmt"
	"strings"
)

// CalibrationPolicy 是创建校准记录时的业务策略。
type CalibrationPolicy struct {
	RequireOwner  bool
	RequiredLabel string
	MaxActive     int
}

// CalibrationService 是校准记录核心服务：创建、流转、完成、查询。
type CalibrationService struct {
	store     *CalibrationStore
	audit     *OpsAudit
	state     *OpsStateMachine
	policy    CalibrationPolicy
	clock     OpsClock
	engine    *CalibrationEngine
	sensors   *SensorStore
	stats     *CalibrationStatsService
	reports   *CalibrationReportBuilder
	batch     *CalibrationBatch
	scheduler *CalibrationScheduler
	idGen     func() string
}

func newCalibrationService(store *CalibrationStore, sensors *SensorStore) *CalibrationService {
	svc := &CalibrationService{
		store:   store,
		audit:   newOpsAudit(),
		state:   newOpsStateMachine(),
		policy:  CalibrationPolicy{RequireOwner: true, RequiredLabel: "site", MaxActive: 1000},
		clock:   newOpsClock(),
		engine:  newCalibrationEngine(),
		sensors: sensors,
		stats:   newCalibrationStatsService(store),
		reports: newCalibrationReportBuilder(store, newOpsClock()),
		batch:   newCalibrationBatch(newOpsService()),
		idGen:   newCalibrationID,
	}
	svc.scheduler = newCalibrationScheduler(sensors, svc)
	return svc
}

func (s *CalibrationService) policyCheck(record OpsRecord) error {
	if s.policy.RequireOwner && strings.TrimSpace(record.Owner) == "" {
		return fmt.Errorf("%w: owner required", ErrOpsPolicy)
	}
	if s.policy.RequiredLabel != "" && record.LabelValue(s.policy.RequiredLabel) == "" {
		return fmt.Errorf("%w: %s label required", ErrOpsPolicy, s.policy.RequiredLabel)
	}
	if record.Priority == "" {
		return fmt.Errorf("%w: priority required", ErrOpsPolicy)
	}
	return nil
}

func (s *CalibrationService) Create(ctx context.Context, input CalibrationInput) (OpsRecord, error) {
	record, err := ValidateCalibrationInput(input, s.sensors)
	if err != nil {
		return OpsRecord{}, err
	}
	if err := s.policyCheck(record); err != nil {
		return OpsRecord{}, err
	}
	if _, active := s.store.ActiveForSensor(ctx, record.SensorID); active {
		return OpsRecord{}, fmt.Errorf("%w: sensor already has an active calibration", ErrOpsConflict)
	}
	record.ID = s.idGen()
	record.Status = OpsStatusQueued
	record.CreatedAt = s.clock.Stamp()
	record.UpdatedAt = record.CreatedAt
	if err := s.store.Put(ctx, record); err != nil {
		return OpsRecord{}, err
	}
	s.audit.Add(record.ID, "created", record.Owner)
	return record, nil
}

func (s *CalibrationService) Get(ctx context.Context, id string) (OpsRecord, error) {
	return s.store.Get(ctx, id)
}

// Transition 把记录按状态机流转到目标状态；流转到 closed 时把测量结果写回传感器。
func (s *CalibrationService) Transition(ctx context.Context, id string, expected int, target OpsStatus, actor string) (OpsRecord, error) {
	record, err := s.store.Get(ctx, id)
	if err != nil {
		return OpsRecord{}, err
	}
	if expected > 0 && expected != record.Revision {
		return OpsRecord{}, ErrOpsConflict
	}
	if !opsStatusValid(target) {
		return OpsRecord{}, fmt.Errorf("%w: unknown target %q", ErrOpsInvalid, target)
	}
	if err := s.state.Move(record.Status, target, "operator transition"); err != nil {
		return OpsRecord{}, err
	}
	record.Status = target
	if target == OpsStatusClosed {
		if err := s.applySensorResult(ctx, &record); err != nil {
			return OpsRecord{}, err
		}
		record.CompletedAt = s.clock.Stamp()
	}
	updated, err := s.store.Update(ctx, record, expected)
	if err != nil {
		return OpsRecord{}, err
	}
	s.audit.Add(updated.ID, "status_changed", actor)
	return updated, nil
}

// Complete 录入测量值并计算漂移，记录进入 reviewing 等待复核。
func (s *CalibrationService) Complete(ctx context.Context, id string, expected int, measured float64, actor string) (OpsRecord, error) {
	record, err := s.store.Get(ctx, id)
	if err != nil {
		return OpsRecord{}, err
	}
	if expected > 0 && expected != record.Revision {
		return OpsRecord{}, ErrOpsConflict
	}
	if record.Status != OpsStatusActive && record.Status != OpsStatusPaused {
		return OpsRecord{}, fmt.Errorf("%w: only active or paused records accept measurements", ErrOpsTransition)
	}
	if err := s.engine.ValidateMeasurement(measured); err != nil {
		return OpsRecord{}, err
	}
	sensor, err := s.sensors.Find(record.SensorID)
	if err != nil {
		return OpsRecord{}, err
	}
	drift := s.engine.ComputeDrift(measured, sensor.ReferencePpm)
	record.MeasuredPpm = measured
	record.DriftPpm = drift
	record.TolerancePpm = sensor.Tolerance()
	record.Result = s.engine.Judge(drift, record.TolerancePpm)
	record.Status = OpsStatusReviewing
	updated, err := s.store.Update(ctx, record, expected)
	if err != nil {
		return OpsRecord{}, err
	}
	s.audit.Add(updated.ID, "measurement_recorded", actor)
	return updated, nil
}

// applySensorResult 把已关闭记录的漂移值写回传感器。
func (s *CalibrationService) applySensorResult(ctx context.Context, record *OpsRecord) error {
	if record.Result == "" {
		return nil
	}
	return s.sensors.ApplyDrift(ctx, record.SensorID, record.DriftPpm, record.Result)
}

// Search 按查询条件过滤并分页；status=active 视为“进行中”聚合口径。
func (s *CalibrationService) Search(ctx context.Context, q CalibrationQuery) (OpsPage, error) {
	items, err := s.store.List(ctx)
	if err != nil {
		return OpsPage{}, err
	}
	filtered := make([]OpsRecord, 0, len(items))
	for _, item := range items {
		if calibrationSearchMatch(item, q) {
			filtered = append(filtered, item)
		}
	}
	sortOpsRecords(filtered)
	q = calibrationQueryDefaults(q)
	start, end := opsBounds(len(filtered), q.Page, q.PageSize)
	return OpsPage{Items: filtered[start:end], Page: q.Page, PageSize: q.PageSize, Total: len(filtered), HasNext: end < len(filtered)}, nil
}

func (s *CalibrationService) Audit(id string) []OpsEvent { return s.audit.For(id) }
func (s *CalibrationService) Count() int                 { return s.store.Count() }
func (s *CalibrationService) ListAll(ctx context.Context) ([]OpsRecord, error) {
	return s.store.List(ctx)
}
func (s *CalibrationService) Stats(ctx context.Context) (CalibrationStats, error) {
	return s.stats.Snapshot(ctx)
}
func (s *CalibrationService) Report(ctx context.Context) (CalibrationReport, error) {
	return s.reports.Build(ctx)
}

// ActiveForSensor 返回某传感器当前未关闭的校准记录。
func (s *CalibrationService) ActiveForSensor(ctx context.Context, sensorID string) (OpsRecord, bool) {
	return s.store.ActiveForSensor(ctx, sensorID)
}

// Reconcile 触发批量对账。
func (s *CalibrationService) Reconcile(ctx context.Context, ids []string) []ReconcileResult {
	return s.batch.Reconcile(ctx, s, ids)
}

// PendingFlags 返回尚未落地的对账标志数。
func (s *CalibrationService) PendingFlags() int { return s.batch.PendingFlags() }

// ScheduleSuggest 返回当前排期建议。
func (s *CalibrationService) ScheduleSuggest(ctx context.Context) ([]ScheduleSuggestion, error) {
	return s.scheduler.Suggest(ctx)
}

// calibrationSearchMatch 执行查询匹配；active 查询同时命中所有“进行中”状态。
func calibrationSearchMatch(item OpsRecord, q CalibrationQuery) bool {
	if q.Subject != "" && !strings.Contains(strings.ToLower(item.Subject), strings.ToLower(q.Subject)) {
		return false
	}
	if q.Status != "" {
		if q.Status == OpsStatusActive {
			if !opsStatusInProgress(item.Status) {
				return false
			}
		} else if item.Status != q.Status {
			return false
		}
	}
	if q.Priority != "" && item.Priority != q.Priority {
		return false
	}
	if q.Owner != "" && item.Owner != q.Owner {
		return false
	}
	if q.SensorID != "" && item.SensorID != q.SensorID {
		return false
	}
	return true
}

func calibrationQueryDefaults(q CalibrationQuery) CalibrationQuery {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 {
		q.PageSize = 25
	}
	if q.PageSize > 200 {
		q.PageSize = 200
	}
	return q
}
