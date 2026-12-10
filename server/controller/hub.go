package controller

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	defaultSampleInterval = 1 * time.Second
	defaultRPCTimeout     = 500 * time.Millisecond
	defaultMaxWSClients   = 16
	wsClientBufferSize    = 8
)

var (
	ErrTooManySubscribers = errors.New("too many websocket subscribers")
	ErrHubStopped         = errors.New("monitor hub stopped")
)

type BroadcastFrame struct {
	Sample   MonitorSample
	Prepared *websocket.PreparedMessage
}

type HubOptions struct {
	Interval   time.Duration
	RPCTimeout time.Duration
	Capacity   int
	MaxClients int
}

type Hub struct {
	provider   ControllerProvider
	collector  *OSCollector
	ring       *RingBuffer
	interval   time.Duration
	rpcTimeout time.Duration
	maxClients int

	lifecycleMu sync.Mutex
	mu          sync.Mutex
	started     bool
	cancel      context.CancelFunc
	wg          sync.WaitGroup
	nextSubID   uint64
	subscribers map[uint64]chan BroadcastFrame

	wsMu    sync.Mutex
	wsConns map[*websocket.Conn]struct{}
	wsWg    sync.WaitGroup
}

func NewHub(provider ControllerProvider, opts HubOptions) *Hub {
	if provider == nil {
		provider = NewMockProvider("")
	}
	interval := opts.Interval
	if interval <= 0 {
		interval = defaultSampleInterval
	}
	rpcTimeout := opts.RPCTimeout
	if rpcTimeout <= 0 {
		rpcTimeout = defaultRPCTimeout
	}
	maxClients := opts.MaxClients
	if maxClients <= 0 {
		maxClients = defaultMaxWSClients
	}
	return &Hub{
		provider:    provider,
		collector:   NewOSCollector(),
		ring:        NewRingBuffer(opts.Capacity),
		interval:    interval,
		rpcTimeout:  rpcTimeout,
		maxClients:  maxClients,
		subscribers: make(map[uint64]chan BroadcastFrame),
		wsConns:     make(map[*websocket.Conn]struct{}),
	}
}

func (h *Hub) Start() {
	h.lifecycleMu.Lock()
	defer h.lifecycleMu.Unlock()

	h.mu.Lock()
	if h.started {
		h.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	h.cancel = cancel
	h.started = true
	// Account for the sampler goroutine under h.mu so a concurrent Stop() never races Wait().
	h.wg.Add(1)
	h.mu.Unlock()

	// Seed an initial sample immediately so snapshot/history work before the first tick.
	h.sampleAndBroadcast(ctx)

	go func() {
		defer h.wg.Done()
		ticker := time.NewTicker(h.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				h.sampleAndBroadcast(ctx)
			}
		}
	}()
}

func (h *Hub) Stop() {
	h.lifecycleMu.Lock()
	defer h.lifecycleMu.Unlock()

	h.mu.Lock()
	if !h.started {
		h.mu.Unlock()
		return
	}
	cancel := h.cancel
	h.cancel = nil
	h.started = false
	h.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	h.wg.Wait()

	h.mu.Lock()
	for id, ch := range h.subscribers {
		close(ch)
		delete(h.subscribers, id)
	}
	h.mu.Unlock()

	h.wsMu.Lock()
	for conn := range h.wsConns {
		_ = conn.Close()
	}
	h.wsMu.Unlock()
	h.wsWg.Wait()
}

func (h *Hub) trackWS(conn *websocket.Conn) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.started {
		return false
	}
	h.wsMu.Lock()
	h.wsConns[conn] = struct{}{}
	h.wsWg.Add(1)
	h.wsMu.Unlock()
	return true
}

func (h *Hub) untrackWS(conn *websocket.Conn) {
	h.wsMu.Lock()
	_, ok := h.wsConns[conn]
	if ok {
		delete(h.wsConns, conn)
	}
	h.wsMu.Unlock()
	if ok {
		h.wsWg.Done()
	}
}

func (h *Hub) Overview(ctx context.Context) (OverviewSnapshot, error) {
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, h.rpcTimeout)
		defer cancel()
	}
	return h.provider.GetOverview(ctx)
}

func (h *Hub) Snapshot() (MonitorSample, bool) {
	return h.ring.Latest()
}

func (h *Hub) History(window time.Duration, maxPoints int) []MonitorSample {
	return h.ring.History(window, maxPoints)
}

func (h *Hub) Subscribe() (uint64, <-chan BroadcastFrame, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.started {
		return 0, nil, ErrHubStopped
	}
	if len(h.subscribers) >= h.maxClients {
		return 0, nil, ErrTooManySubscribers
	}
	h.nextSubID++
	id := h.nextSubID
	ch := make(chan BroadcastFrame, wsClientBufferSize)
	h.subscribers[id] = ch
	return id, ch, nil
}

func (h *Hub) Unsubscribe(id uint64) {
	h.mu.Lock()
	if ch, ok := h.subscribers[id]; ok {
		delete(h.subscribers, id)
		close(ch)
	}
	h.mu.Unlock()
}

func (h *Hub) sampleAndBroadcast(parent context.Context) {
	osSnap := h.collector.Collect()
	rpcCtx, cancel := context.WithTimeout(parent, h.rpcTimeout)
	rtSnap, err := h.provider.GetRuntimeMetrics(rpcCtx)
	cancel()
	if err != nil {
		rtSnap = RuntimeMetricsSnapshot{
			TimestampMs:    osSnap.TimestampMs,
			AgentAvailable: false,
			Ecat: EcatMetrics{
				Available: false,
				Offline:   true,
				AlState:   "OFFLINE",
				Message:   err.Error(),
			},
			Plc: PlcMetrics{
				Available: false,
				State:     "OFFLINE",
				Message:   err.Error(),
			},
		}
	}
	if rtSnap.TimestampMs == 0 {
		rtSnap.TimestampMs = osSnap.TimestampMs
	}
	sample := MonitorSample{
		TimestampMs: osSnap.TimestampMs,
		OS:          osSnap,
		Runtime:     rtSnap,
	}
	h.ring.Push(sample)

	h.mu.Lock()
	hasSubs := len(h.subscribers) > 0
	h.mu.Unlock()

	frame := BroadcastFrame{Sample: sample}
	if hasSubs {
		if raw, mErr := json.Marshal(sample); mErr == nil {
			if pm, pErr := websocket.NewPreparedMessage(websocket.TextMessage, raw); pErr == nil {
				frame.Prepared = pm
			}
		}
	}

	h.mu.Lock()
	for _, ch := range h.subscribers {
		select {
		case ch <- frame:
		default:
			// Slow WS client: drop current frame rather than blocking the 1s sampler.
		}
	}
	h.mu.Unlock()
}
