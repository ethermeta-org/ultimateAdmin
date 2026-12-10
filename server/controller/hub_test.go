package controller

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type stubProvider struct {
	err     error
	metrics RuntimeMetricsSnapshot
}

func (s *stubProvider) GetOverview(_ context.Context) (OverviewSnapshot, error) {
	if s.err != nil {
		return OverviewSnapshot{}, s.err
	}
	return OverviewSnapshot{NodeName: "ctrl-test", AgentAvailable: true}, nil
}

func (s *stubProvider) GetRuntimeMetrics(_ context.Context) (RuntimeMetricsSnapshot, error) {
	if s.err != nil {
		return RuntimeMetricsSnapshot{}, s.err
	}
	return s.metrics, nil
}

func TestHubDegradedFallbackAndSubscription(t *testing.T) {
	p := &stubProvider{err: errors.New("runtime offline")}
	hub := NewHub(p, HubOptions{
		Interval:   20 * time.Millisecond,
		RPCTimeout: 50 * time.Millisecond,
		Capacity:   32,
		MaxClients: 2,
	})
	hub.Start()
	defer hub.Stop()

	snap, ok := hub.Snapshot()
	if !ok {
		t.Fatal("expected immediate initial sample on Start")
	}
	if snap.Runtime.AgentAvailable || !snap.Runtime.Ecat.Offline || snap.Runtime.Plc.State != "OFFLINE" {
		t.Fatalf("expected honest degraded snapshot, got %+v", snap.Runtime)
	}

	id1, ch1, err := hub.Subscribe()
	if err != nil {
		t.Fatalf("subscribe 1: %v", err)
	}
	defer hub.Unsubscribe(id1)

	id2, ch2, err := hub.Subscribe()
	if err != nil {
		t.Fatalf("subscribe 2: %v", err)
	}
	defer hub.Unsubscribe(id2)

	if _, _, err := hub.Subscribe(); !errors.Is(err, ErrTooManySubscribers) {
		t.Fatalf("expected ErrTooManySubscribers, got %v", err)
	}

	select {
	case frame, ok := <-ch1:
		if !ok || frame.Sample.TimestampMs == 0 || frame.Prepared == nil {
			t.Fatalf("unexpected sample from ch1: ok=%v", ok)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for hub broadcast")
	}
	_ = ch2

	hub.Stop()
	if _, _, err := hub.Subscribe(); !errors.Is(err, ErrHubStopped) {
		t.Fatalf("expected ErrHubStopped after Stop, got %v", err)
	}
}

func TestHubConcurrentStartStopSubscribe(t *testing.T) {
	p := &stubProvider{}
	hub := NewHub(p, HubOptions{
		Interval:   5 * time.Millisecond,
		RPCTimeout: 25 * time.Millisecond,
		Capacity:   32,
		MaxClients: 32,
	})
	hub.Start()
	defer hub.Stop()

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				if idx%3 == 0 && j == 10 {
					hub.Stop()
					hub.Start()
					continue
				}
				id, ch, err := hub.Subscribe()
				if err == nil {
					select {
					case <-ch:
					default:
					}
					hub.Unsubscribe(id)
				}
				_, _ = hub.Snapshot()
			}
		}(i)
	}
	wg.Wait()
	hub.Stop()
	if _, _, err := hub.Subscribe(); !errors.Is(err, ErrHubStopped) {
		t.Fatalf("expected ErrHubStopped after Stop, got %v", err)
	}
}
