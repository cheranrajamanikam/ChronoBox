package otel

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// SpanBatchHandler is invoked whenever the receiver flushes a batch of decoded spans.
type SpanBatchHandler func(spans []types.Span)

// ReceiverConfig configures the OTLP/HTTP JSON trace receiver server.
type ReceiverConfig struct {
	Addr          string
	MaxBatchSize  int
	FlushInterval time.Duration
	QueueCapacity int
	Handler       SpanBatchHandler
}

// Receiver listens on :4318 (by default) for POST /v1/traces payloads.
type Receiver struct {
	cfg      ReceiverConfig
	server   *http.Server
	listener net.Listener
	ch       chan types.Span
	wg       sync.WaitGroup
	mu       sync.RWMutex
	addr     string
	stopOnce sync.Once
	done     chan struct{}
	received atomic.Int64
	flushed  atomic.Int64
	dropped  atomic.Int64
	spansMu  sync.Mutex
	recent   []types.Span
}

// NewReceiver constructs an OTLP/HTTP receiver with sensible defaults.
func NewReceiver(cfg ReceiverConfig) *Receiver {
	if cfg.Addr == "" {
		cfg.Addr = ":4318"
	}
	if cfg.MaxBatchSize <= 0 {
		cfg.MaxBatchSize = 64
	}
	if cfg.FlushInterval <= 0 {
		cfg.FlushInterval = 200 * time.Millisecond
	}
	if cfg.QueueCapacity <= 0 {
		cfg.QueueCapacity = 4096
	}
	mux := http.NewServeMux()
	r := &Receiver{
		cfg:  cfg,
		ch:   make(chan types.Span, cfg.QueueCapacity),
		done: make(chan struct{}),
	}
	mux.HandleFunc("/v1/traces", r.handleTraces)
	mux.HandleFunc("/health", r.handleHealth)
	r.server = &http.Server{
		Addr:              cfg.Addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	return r
}

// Start binds the TCP listener and begins serving + batch flushing.
func (r *Receiver) Start(ctx context.Context) error {
	ln, err := net.Listen("tcp", r.cfg.Addr)
	if err != nil {
		return err
	}
	r.mu.Lock()
	r.listener = ln
	r.addr = ln.Addr().String()
	r.mu.Unlock()

	r.wg.Add(1)
	go r.flushLoop()

	r.wg.Add(1)
	go func() {
		defer r.wg.Done()
		if err := r.server.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return
		}
	}()

	go func() {
		select {
		case <-ctx.Done():
			shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = r.Shutdown(shutCtx)
		case <-r.done:
		}
	}()
	return nil
}

// Addr returns the bound listen address after Start.
func (r *Receiver) Addr() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.addr
}

// Stats returns receiver ingestion counters.
func (r *Receiver) Stats() (received, flushed, dropped int64) {
	return r.received.Load(), r.flushed.Load(), r.dropped.Load()
}

// RecentSpans returns a snapshot of recently ingested spans.
func (r *Receiver) RecentSpans() []types.Span {
	r.spansMu.Lock()
	defer r.spansMu.Unlock()
	cp := make([]types.Span, len(r.recent))
	copy(cp, r.recent)
	return cp
}

// Shutdown gracefully stops HTTP serving and drains pending span batches.
func (r *Receiver) Shutdown(ctx context.Context) error {
	var err error
	r.stopOnce.Do(func() {
		err = r.server.Shutdown(ctx)
		close(r.done)
		r.wg.Wait()
	})
	return err
}

func (r *Receiver) handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok", "service": "chronobox-otlp"})
}

func (r *Receiver) handleTraces(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var reader io.Reader = http.MaxBytesReader(w, req.Body, 16<<20)
	if strings.EqualFold(req.Header.Get("Content-Encoding"), "gzip") {
		gz, err := gzip.NewReader(reader)
		if err != nil {
			http.Error(w, "invalid gzip payload", http.StatusBadRequest)
			return
		}
		defer gz.Close()
		reader = gz
	}

	spans, err := DecodeOTLPJSON(reader)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	accepted := 0
	for _, s := range spans {
		r.received.Add(1)
		select {
		case r.ch <- s:
			accepted++
		default:
			r.dropped.Add(1)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"partialSuccess": map[string]any{
			"rejectedSpans": len(spans) - accepted,
		},
	})
}

func (r *Receiver) flushLoop() {
	defer r.wg.Done()
	ticker := time.NewTicker(r.cfg.FlushInterval)
	defer ticker.Stop()

	batch := make([]types.Span, 0, r.cfg.MaxBatchSize)
	flush := func() {
		if len(batch) == 0 {
			return
		}
		out := make([]types.Span, len(batch))
		copy(out, batch)
		batch = batch[:0]

		r.flushed.Add(int64(len(out)))
		r.spansMu.Lock()
		r.recent = append(r.recent, out...)
		if len(r.recent) > 1024 {
			r.recent = append([]types.Span(nil), r.recent[len(r.recent)-1024:]...)
		}
		r.spansMu.Unlock()

		if r.cfg.Handler != nil {
			r.cfg.Handler(out)
		}
	}

	for {
		select {
		case s := <-r.ch:
			batch = append(batch, s)
			if len(batch) >= r.cfg.MaxBatchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		case <-r.done:
			for {
				select {
				case s := <-r.ch:
					batch = append(batch, s)
					if len(batch) >= r.cfg.MaxBatchSize {
						flush()
					}
				default:
					flush()
					return
				}
			}
		}
	}
}
