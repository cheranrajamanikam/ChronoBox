package proxy

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// CassetteSink persists recorded cassette entries during Record mode.
type CassetteSink interface {
	PutCassette(entry types.CassetteEntry) error
}

// MemoryCassetteStore is a thread-safe in-memory CassetteSink used by proxies and tests.
type MemoryCassetteStore struct {
	mu      sync.RWMutex
	entries []types.CassetteEntry
}

func (m *MemoryCassetteStore) PutCassette(entry types.CassetteEntry) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.entries = append(m.entries, entry)
	return nil
}

func (m *MemoryCassetteStore) Entries() []types.CassetteEntry {
	m.mu.RLock()
	defer m.mu.RUnlock()
	cp := make([]types.CassetteEntry, len(m.entries))
	copy(cp, m.entries)
	return cp
}

// RecordProxy forwards HTTP/HTTPS requests to an upstream LLM/MCP API and records cassettes.
type RecordProxy struct {
	upstream *url.URL
	client   *http.Client
	sink     CassetteSink
	stepSeq  atomic.Int64
	provider string
}

// NewRecordProxy creates a transparent recording reverse proxy targeting upstreamURL.
func NewRecordProxy(upstreamURL, provider string, sink CassetteSink) (*RecordProxy, error) {
	u, err := url.Parse(upstreamURL)
	if err != nil {
		return nil, fmt.Errorf("parse upstream URL: %w", err)
	}
	return &RecordProxy{
		upstream: u,
		client:   &http.Client{Timeout: 5 * time.Minute},
		sink:     sink,
		provider: provider,
	}, nil
}

// ServeHTTP proxies the request upstream, streams bytes back to the client, and stores a cassette entry.
func (p *RecordProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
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

	target := *p.upstream
	target.Path = strings.TrimRight(p.upstream.Path, "/") + "/" + strings.TrimLeft(r.URL.Path, "/")
	target.RawQuery = r.URL.RawQuery

	outReq, err := http.NewRequestWithContext(r.Context(), r.Method, target.String(), bytes.NewReader(reqBody))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	for k, vals := range r.Header {
		if strings.EqualFold(k, "Host") || strings.EqualFold(k, "Accept-Encoding") {
			continue
		}
		for _, v := range vals {
			outReq.Header.Add(k, v)
		}
	}

	resp, err := p.client.Do(outReq)
	if err != nil {
		http.Error(w, fmt.Sprintf("upstream error: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	hdrs := make(map[string]string)
	for k, vals := range resp.Header {
		if len(vals) > 0 {
			val := strings.Join(vals, ",")
			hdrs[k] = val
			if !strings.EqualFold(k, "Content-Length") {
				w.Header().Set(k, val)
			}
		}
	}
	w.WriteHeader(resp.StatusCode)

	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	isSSE := strings.Contains(ct, "text/event-stream")

	entry := types.CassetteEntry{
		ID:            uuid.NewString(),
		StepIndex:     stepIdx,
		Protocol:      norm.Provider,
		Provider:      norm.Provider,
		Model:         norm.Model,
		Endpoint:      norm.Endpoint,
		Method:        norm.Method,
		CanonicalHash: fp,
		ToolCallID:    toolCallID,
		RequestBody:   string(reqBody),
		ResponseCode:  resp.StatusCode,
		ResponseHdrs:  hdrs,
		IsStream:      isSSE,
		CreatedAt:     time.Now().UTC(),
	}

	if isSSE {
		var rawBuf bytes.Buffer
		fw := &flushWriter{w: w, buf: &rawBuf}
		tap, _ := TapOpenAISSE(resp.Body, fw)
		entry.ResponseBody = rawBuf.String()
		entry.SSEFrames = tap.Frames
		entry.InputTokens = tap.InputTokens
		entry.OutputTokens = tap.OutputTokens
		if norm.Provider == "anthropic" {
			sum := ParseAnthropicSSE(tap.Frames)
			entry.InputTokens = sum.InputTokens
			entry.OutputTokens = sum.OutputTokens
		} else if norm.Provider == "gemini" {
			sum := ParseGeminiSSE(tap.Frames)
			entry.InputTokens = sum.InputTokens
			entry.OutputTokens = sum.OutputTokens
		}
	} else {
		bodyBytes, _ := io.ReadAll(resp.Body)
		_, _ = w.Write(bodyBytes)
		entry.ResponseBody = string(bodyBytes)
	}
	entry.LatencyMS = time.Since(start).Milliseconds()

	if p.sink != nil {
		_ = p.sink.PutCassette(entry)
	}
}

type flushWriter struct {
	w   http.ResponseWriter
	buf *bytes.Buffer
}

func (f *flushWriter) Write(p []byte) (int, error) {
	_, _ = f.buf.Write(p)
	n, err := f.w.Write(p)
	if fl, ok := f.w.(http.Flusher); ok {
		fl.Flush()
	}
	return n, err
}
