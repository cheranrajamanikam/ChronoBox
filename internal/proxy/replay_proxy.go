package proxy

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// ReplayProxy serves recorded LLM/MCP responses and bit-for-bit SSE streams at $0 API cost.
type ReplayProxy struct {
	matcher   *Matcher
	provider  string
	stepSeq   atomic.Int64
	hits      atomic.Int64
	misses    atomic.Int64
	mu        sync.Mutex
	costSaved float64
	delayFn   func(deltaMS int64)
}

// NewReplayProxy constructs a deterministic offline replay proxy.
func NewReplayProxy(matcher *Matcher, provider string) *ReplayProxy {
	return &ReplayProxy{
		matcher:  matcher,
		provider: provider,
	}
}

// SetFrameDelayFunc injects a pacing callback invoked between SSE frames (used by PaceController).
func (p *ReplayProxy) SetFrameDelayFunc(fn func(deltaMS int64)) {
	p.mu.Lock()
	p.delayFn = fn
	p.mu.Unlock()
}

// Reset resets the step counter and replay statistics.
func (p *ReplayProxy) Reset() {
	p.stepSeq.Store(0)
	p.hits.Store(0)
	p.misses.Store(0)
	p.mu.Lock()
	p.costSaved = 0
	p.mu.Unlock()
}

// Stats returns hits, misses, and cumulative upstream API cost saved (USD).
func (p *ReplayProxy) Stats() (hits, misses int64, costSavedUSD float64) {
	p.mu.Lock()
	saved := p.costSaved
	p.mu.Unlock()
	return p.hits.Load(), p.misses.Load(), saved
}

// CostSavedUSD returns the total dollar cost avoided by replaying cassettes instead of calling upstream.
func (p *ReplayProxy) CostSavedUSD() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.costSaved
}

// ServeHTTP matches the incoming request and emits the recorded response or SSE stream bit-for-bit.
func (p *ReplayProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	reqBody, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<20))
	if err != nil {
		http.Error(w, "failed to read request body", http.StatusBadRequest)
		return
	}
	_ = r.Body.Close()

	norm := NormalizeRequest(p.provider, r.Method, r.URL.Path, r.Header, reqBody)
	toolCallID := r.Header.Get("X-ChronoBox-Tool-Call-ID")
	fp := FingerprintNormalized(norm, toolCallID)
	stepIdx := int(p.stepSeq.Add(1))

	res, err := p.matcher.Match(stepIdx, fp, toolCallID, norm.Model)
	if err != nil {
		p.misses.Add(1)
		http.Error(w, fmt.Sprintf(`{"error":%q,"step":%d,"canonical_hash":%q}`, err.Error(), stepIdx, fp), http.StatusNotFound)
		return
	}

	p.hits.Add(1)
	p.mu.Lock()
	p.costSaved += res.Entry.CostUSD
	delayFn := p.delayFn
	p.mu.Unlock()

	for k, v := range res.Entry.ResponseHdrs {
		if strings.EqualFold(k, "Content-Length") || strings.EqualFold(k, "Transfer-Encoding") {
			continue
		}
		w.Header().Set(k, v)
	}
	w.Header().Set("X-ChronoBox-Replay", "true")
	w.Header().Set("X-ChronoBox-Match-Rule", res.Rule)
	w.Header().Set("X-ChronoBox-Cost-USD", "0.00")

	status := res.Entry.ResponseCode
	if status == 0 {
		status = http.StatusOK
	}

	if res.Entry.IsStream && len(res.Entry.SSEFrames) > 0 {
		if w.Header().Get("Content-Type") == "" {
			w.Header().Set("Content-Type", "text/event-stream")
		}
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(status)
		fl, canFlush := w.(http.Flusher)
		for _, frame := range res.Entry.SSEFrames {
			if delayFn != nil && frame.DeltaMS > 0 {
				delayFn(frame.DeltaMS)
			}
			_, _ = io.WriteString(w, formatSSEFrame(frame))
			if canFlush {
				fl.Flush()
			}
		}
		return
	}

	if w.Header().Get("Content-Type") == "" {
		w.Header().Set("Content-Type", "application/json")
	}
	w.WriteHeader(status)
	_, _ = io.WriteString(w, res.Entry.ResponseBody)
}

func formatSSEFrame(f types.SSEFrame) string {
	if f.Raw != "" {
		return f.Raw
	}
	var b strings.Builder
	if f.Event != "" {
		b.WriteString("event: ")
		b.WriteString(f.Event)
		b.WriteByte('\n')
	}
	b.WriteString("data: ")
	b.WriteString(f.Data)
	b.WriteString("\n\n")
	return b.String()
}

// ReplaySSEFrames replays SSE frames into w with optional pace function.
func ReplaySSEFrames(frames []types.SSEFrame, w io.Writer, delayFn func(int64)) error {
	for _, f := range frames {
		if delayFn != nil && f.DeltaMS > 0 {
			delayFn(f.DeltaMS)
		}
		if _, err := io.WriteString(w, formatSSEFrame(f)); err != nil {
			return err
		}
		if delayFn == nil {
			_ = time.Duration(0)
		}
	}
	return nil
}
