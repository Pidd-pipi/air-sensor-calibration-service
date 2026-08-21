package main

import (
	"context"
	"strings"
	"sync"
)

// ReconcileResult 是批量对账的单条结果。
type ReconcileResult struct {
	RecordID string `json:"record_id"`
	OK       bool   `json:"ok"`
	Issue    string `json:"issue,omitempty"`
}

// CalibrationBatch 并发对账校准记录：逐条校验不变量，失败记录写入标志归档。
// 无论是否出现错误分支，任务都必须正常结束并覆盖全部记录。
type CalibrationBatch struct {
	workers int
	ops     *OpsService
}

func newCalibrationBatch(ops *OpsService) *CalibrationBatch {
	return &CalibrationBatch{workers: 4, ops: ops}
}

// Reconcile 并发处理全部记录；错误分支不能导致结果通道永不关闭。
func (b *CalibrationBatch) Reconcile(ctx context.Context, svc *CalibrationService, ids []string) []ReconcileResult {
	results := make(chan ReconcileResult, len(ids))
	var wg sync.WaitGroup
	for _, id := range ids {
		wg.Add(1)
		go func(recordID string) {
			defer wg.Done()
			rec, err := svc.Get(ctx, recordID)
			if err != nil {
				results <- ReconcileResult{RecordID: recordID, OK: false, Issue: err.Error()}
				return
			}
			if issue := b.reconcileIssue(rec); issue != "" {
				if _, flagErr := b.ops.Flag(ctx, rec.ID, issue); flagErr != nil {
					results <- ReconcileResult{RecordID: recordID, OK: false, Issue: flagErr.Error()}
					return
				}
				results <- ReconcileResult{RecordID: recordID, OK: false, Issue: issue}
				return
			}
			results <- ReconcileResult{RecordID: recordID, OK: true}
		}(id)
	}
	wg.Wait()
	close(results)
	out := make([]ReconcileResult, 0, len(ids))
	for res := range results {
		out = append(out, res)
	}
	return out
}

func (b *CalibrationBatch) PendingFlags() int { return b.ops.PendingCount() }

// reconcileIssue 校验单条记录的业务不变量，返回空串表示通过。
func (b *CalibrationBatch) reconcileIssue(rec OpsRecord) string {
	if strings.TrimSpace(rec.Owner) == "" {
		return "missing owner"
	}
	if rec.SensorID == "" {
		return "missing sensor"
	}
	if rec.Status == OpsStatusActive && rec.CompletedAt != "" {
		return "inconsistent completion time"
	}
	if rec.Terminal() && rec.CompletedAt == "" {
		return "closed without completion time"
	}
	if rec.Result != "" && rec.Result != CalibrationResultPass && rec.Result != CalibrationResultFail && rec.Result != CalibrationResultNA {
		return "unknown result"
	}
	return ""
}
