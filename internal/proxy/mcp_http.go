package proxy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// MCPHTTPProxy records or replays MCP JSON-RPC over HTTP POST + optional SSE transport.
type MCPHTTPProxy struct {
	mode     MCPMode
	upstream string
	client   *http.Client
	sink     CassetteSink
	matcher  *Matcher
	stepSeq  atomic.Int64
}

// NewMCPHTTPProxy constructs an MCP HTTP/SSE proxy in record or replay mode.
func NewMCPHTTPProxy(mode MCPMode, upstream string, sink CassetteSink, matcher *Matcher) *MCPHTTPProxy {
	return &MCPHTTPProxy{
		mode:     mode,
		upstream: strings.TrimRight(upstream, "/"),
		client:   &http.Client{Timeout: 60 * time.Second},
		sink:     sink,
		matcher:  matcher,
	}
}

// ServeHTTP handles MCP JSON-RPC POST requests in either Record or deterministic $0 Replay mode.
func (p *MCPHTTPProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8<<20))
	if err != nil {
		http.Error(w, "failed to read MCP request", http.StatusBadRequest)
		return
	}
	_ = r.Body.Close()

	var msg JSONRPCMessage
	_ = json.Unmarshal(body, &msg)
	callID := idToString(msg.ID)
	endpoint := r.URL.Path
	if endpoint == "" {
		endpoint = "/mcp"
	}
	fp, _ := FingerprintRequest("mcp", endpoint+":"+msg.Method, body, callID)
	stepIdx := int(p.stepSeq.Add(1))

	if p.mode == MCPModeReplay {
		if p.matcher == nil {
			http.Error(w, "mcp matcher unavailable", http.StatusInternalServerError)
			return
		}
		mr, err := p.matcher.Match(stepIdx, fp, callID, "")
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"jsonrpc":"2.0","error":{"code":-32004,"message":%q},"id":%q}`, err.Error(), callID), http.StatusNotFound)
			return
		}
		for k, v := range mr.Entry.ResponseHdrs {
			if !strings.EqualFold(k, "Content-Length") {
				w.Header().Set(k, v)
			}
		}
		w.Header().Set("X-ChronoBox-MCP-Replay", "true")
		if mr.Entry.IsStream && len(mr.Entry.SSEFrames) > 0 {
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(mr.Entry.ResponseCode)
			_ = ReplaySSEFrames(mr.Entry.SSEFrames, w, nil)
			return
		}
		if w.Header().Get("Content-Type") == "" {
			w.Header().Set("Content-Type", "application/json")
		}
		code := mr.Entry.ResponseCode
		if code == 0 {
			code = http.StatusOK
		}
		w.WriteHeader(code)
		_, _ = io.WriteString(w, mr.Entry.ResponseBody)
		return
	}

	// Record mode: forward upstream and store cassette.
	target := p.upstream + r.URL.Path
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	outReq, err := http.NewRequestWithContext(r.Context(), r.Method, target, bytes.NewReader(body))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	outReq.Header.Set("Content-Type", r.Header.Get("Content-Type"))
	if accept := r.Header.Get("Accept"); accept != "" {
		outReq.Header.Set("Accept", accept)
	}

	resp, err := p.client.Do(outReq)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	hdrs := make(map[string]string)
	for k, vals := range resp.Header {
		if len(vals) > 0 {
			hdrs[k] = strings.Join(vals, ",")
			if !strings.EqualFold(k, "Content-Length") {
				w.Header().Set(k, hdrs[k])
			}
		}
	}
	w.WriteHeader(resp.StatusCode)

	isSSE := strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "text/event-stream")
	entry := types.CassetteEntry{
		ID:            uuid.NewString(),
		StepIndex:     stepIdx,
		Protocol:      "mcp-http",
		Provider:      "mcp",
		Endpoint:      endpoint,
		Method:        r.Method,
		CanonicalHash: fp,
		ToolCallID:    callID,
		RequestBody:   string(body),
		ResponseCode:  resp.StatusCode,
		ResponseHdrs:  hdrs,
		IsStream:      isSSE,
		CreatedAt:     time.Now().UTC(),
	}
	if isSSE {
		var buf bytes.Buffer
		fw := &flushWriter{w: w, buf: &buf}
		tap, _ := TapOpenAISSE(resp.Body, fw)
		entry.SSEFrames = tap.Frames
		entry.ResponseBody = buf.String()
	} else {
		respBytes, _ := io.ReadAll(resp.Body)
		_, _ = w.Write(respBytes)
		entry.ResponseBody = string(respBytes)
	}
	if p.sink != nil {
		_ = p.sink.PutCassette(entry)
	}
}
