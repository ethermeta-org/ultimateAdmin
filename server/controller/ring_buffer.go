package controller

import (
	"sync"
	"time"
)

const (
	DefaultRingCapacity = 3600
	minDownsamplePoints = 2
)

type MonitorSample struct {
	TimestampMs int64                  `json:"timestampMs"`
	OS          OSMetricsSnapshot      `json:"os"`
	Runtime     RuntimeMetricsSnapshot `json:"runtime"`
}

type RingBuffer struct {
	mu    sync.RWMutex
	items []MonitorSample
	head  int
	count int
}

func NewRingBuffer(capacity int) *RingBuffer {
	if capacity <= 0 {
		capacity = DefaultRingCapacity
	}
	return &RingBuffer{
		items: make([]MonitorSample, capacity),
	}
}

func (r *RingBuffer) Push(sample MonitorSample) {
	r.mu.Lock()
	r.items[r.head] = sample
	r.head = (r.head + 1) % len(r.items)
	if r.count < len(r.items) {
		r.count++
	}
	r.mu.Unlock()
}

func (r *RingBuffer) Latest() (MonitorSample, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.count == 0 {
		return MonitorSample{}, false
	}
	idx := (r.head - 1 + len(r.items)) % len(r.items)
	return r.items[idx], true
}

// History returns chronological samples within the trailing window, capped to maxPoints while keeping the newest sample.
func (r *RingBuffer) History(window time.Duration, maxPoints int) []MonitorSample {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.count == 0 {
		return []MonitorSample{}
	}

	capLen := len(r.items)
	start := (r.head - r.count + capLen) % capLen
	latestIdx := (r.head - 1 + capLen) % capLen
	hasCutoff := window > 0
	var cutoffMs int64
	if hasCutoff {
		cutoffMs = r.items[latestIdx].TimestampMs - window.Milliseconds()
	}

	firstMatch := r.count
	for i := 0; i < r.count; i++ {
		if !hasCutoff || r.items[(start+i)%capLen].TimestampMs >= cutoffMs {
			firstMatch = i
			break
		}
	}
	matchCount := r.count - firstMatch
	if matchCount <= 0 {
		return []MonitorSample{}
	}

	if maxPoints <= 0 || matchCount <= maxPoints {
		out := make([]MonitorSample, matchCount)
		for i := 0; i < matchCount; i++ {
			out[i] = r.items[(start+firstMatch+i)%capLen]
		}
		return out
	}
	if maxPoints < minDownsamplePoints {
		return []MonitorSample{r.items[latestIdx]}
	}
	out := make([]MonitorSample, maxPoints)
	step := float64(matchCount-1) / float64(maxPoints-1)
	for i := 0; i < maxPoints-1; i++ {
		idx := firstMatch + int(float64(i)*step)
		out[i] = r.items[(start+idx)%capLen]
	}
	out[maxPoints-1] = r.items[latestIdx]
	return out
}
