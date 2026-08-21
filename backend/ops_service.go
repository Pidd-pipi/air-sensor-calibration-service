package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// OpsPolicy 是标志归档的服务策略。
type OpsPolicy struct {
	RequireOwner  bool
	RequiredLabel string
}

// OpsService 是运维标志归档服务：批量对账产出的标志记录统一落到这里。
type OpsService struct {
	store   *OpsStore
	audit   *OpsAudit
	state   *OpsStateMachine
	policy  OpsPolicy
	clock   OpsClock
	mu          sync.Mutex
	pending     []OpsRecord
	failedFlags int
}

func newOpsService() *OpsService {
	return &OpsService{
		store:  newOpsStore(nil),
		audit:  newOpsAudit(),
		state:  newOpsStateMachine(),
		policy: OpsPolicy{RequireOwner: true, RequiredLabel: "site"},
		clock:  newOpsClock(),
	}
}

func (p OpsPolicy) Check(record OpsRecord) error {
	if p.RequireOwner && strings.TrimSpace(record.Owner) == "" {
		return fmt.Errorf("%w: owner required", ErrOpsPolicy)
	}
	if p.RequiredLabel != "" && record.LabelValue(p.RequiredLabel) == "" {
		return fmt.Errorf("%w: %s label required", ErrOpsPolicy, p.RequiredLabel)
	}
	if record.Priority == "" {
		return fmt.Errorf("%w: priority required", ErrOpsPolicy)
	}
	return nil
}

func (s *OpsService) enqueue(record OpsRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pending = append(s.pending, record)
}

func (s *OpsService) dequeue(record OpsRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, item := range s.pending {
		if item.ID == record.ID {
			s.pending = append(s.pending[:i], s.pending[i+1:]...)
			return
		}
	}
}

func (s *OpsService) PendingCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.pending)
}

// Flag 为对账失败记录写入一条标志归档；任何失败路径都必须清理待处理队列。
func (s *OpsService) Flag(ctx context.Context, recordID, reason string) (OpsRecord, error) {
	flag := OpsRecord{
		ID:        "flag-" + recordID,
		SensorID:  recordID,
		Subject:   "reconcile flag: " + reason,
		Owner:     "system",
		Status:    OpsStatusClosed,
		Priority:  OpsPriorityHigh,
		Labels:    map[string]string{"site": "system", "flagged": reason},
		CreatedAt: s.clock.Stamp(),
		UpdatedAt: s.clock.Stamp(),
	}
	s.mu.Lock()
	s.failedFlags++
	s.mu.Unlock()
	s.enqueue(flag)
	if err := s.policy.Check(flag); err != nil {
		s.dequeue(flag)
		return OpsRecord{}, err
	}
	if err := s.store.Put(ctx, flag); err != nil {
		s.dequeue(flag)
		return OpsRecord{}, wrapOps("flag", "ops.store.put", err)
	}
	s.dequeue(flag)
	return flag, nil
}

func (s *OpsService) FlagCount() int { return s.store.Count() }
