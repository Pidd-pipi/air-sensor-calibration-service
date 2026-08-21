package main

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestShutdownWaitsForInflight(t *testing.T) {
	tracker := newRequestTracker()
	handler := requestTrackingMiddleware(tracker, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	srv := httptest.NewServer(handler)
	defer srv.Close()
	done := make(chan struct{})
	go func() {
		_, _ = http.Get(srv.URL)
		close(done)
	}()
	time.Sleep(50 * time.Millisecond)
	if tracker.Inflight() == 0 {
		t.Fatal("tracker must see the in-flight request")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := tracker.Wait(ctx); err != nil {
		t.Fatalf("wait: %v", err)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("request never finished")
	}
}

func TestDrainEnforcesDeadline(t *testing.T) {
	tracker := newRequestTracker()
	block := make(chan struct{})
	handler := requestTrackingMiddleware(tracker, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-block
	}))
	srv := &http.Server{Handler: handler}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(ln) }()
	defer ln.Close()
	go func() { _, _ = http.Get("http://" + ln.Addr().String() + "/") }()
	time.Sleep(50 * time.Millisecond)
	done := make(chan error, 1)
	go func() { done <- drainAndShutdown(srv, tracker, 200*time.Millisecond) }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("expected deadline/drain error for stuck request")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("drainAndShutdown hung without enforcing deadline")
	}
	close(block)
}

func TestWaitRespectsCancel(t *testing.T) {
	tracker := newRequestTracker()
	tracker.Begin()
	defer tracker.End()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan error, 1)
	go func() { done <- tracker.Wait(ctx) }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("Wait must return an error on canceled context")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Wait must not hang after context cancel")
	}
}

func TestBuildHandlerWiresTracker(t *testing.T) {
	handler, tracker := buildHandler()
	srv := httptest.NewServer(handler)
	defer srv.Close()
	done := make(chan struct{})
	go func() {
		_, _ = http.Get(srv.URL + "/health")
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("request never finished")
	}
	if tracker.Total() == 0 {
		t.Fatal("buildHandler must wire the request tracker")
	}
}
