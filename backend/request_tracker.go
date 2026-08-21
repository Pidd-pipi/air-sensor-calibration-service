package main

import (
	"context"
	"net/http"
	"sync"
	"time"
)

// RequestTracker 跟踪在途 HTTP 请求，供优雅关停时排空。
type RequestTracker struct {
	mu       sync.Mutex
	inflight int
	total    int
}

func newRequestTracker() *RequestTracker {
	return &RequestTracker{}
}

func (t *RequestTracker) Begin() {
	t.mu.Lock()
	t.inflight++
	t.total++
	t.mu.Unlock()
}

func (t *RequestTracker) End() {
	t.mu.Lock()
	if t.inflight > 0 {
		t.inflight--
	}
	t.mu.Unlock()
}

func (t *RequestTracker) Inflight() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.inflight
}

// Total 返回累计登记的请求数（含已完成）。
func (t *RequestTracker) Total() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.total
}

// Wait 在 ctx 超时前等待在途请求归零。
func (t *RequestTracker) Wait(ctx context.Context) error {
	for {
		if t.Inflight() == 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Millisecond):
		}
	}
}

// requestTrackingMiddleware 为每个请求登记在途状态。
func requestTrackingMiddleware(tracker *RequestTracker, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tracker.Begin()
		defer tracker.End()
		next.ServeHTTP(w, r)
	})
}
