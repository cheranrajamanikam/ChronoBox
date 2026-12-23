package proxy

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// MCPMode selects record or deterministic replay for MCP proxies.
type MCPMode string

const (
	MCPModeRecord MCPMode = "record"
	MCPModeReplay MCPMode = "replay"
)

// JSONRPCMessage captures a minimal MCP JSON-RPC 2.0 envelope.
type JSONRPCMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   json.RawMessage `json:"error,omitempty"`
}

// MCPStdioProxy intercepts newline-delimited MCP JSON-RPC 2.0 messages over STDIO.
type MCPStdioProxy struct {
	mu      sync.Mutex
	mode    MCPMode
	sink    CassetteSink
	matcher *Matcher
	stepSeq int
}

// NewMCPStdioProxy constructs an MCP STDIO interceptor in record or replay mode.
func NewMCPStdioProxy(mode MCPMode, sink CassetteSink, matcher *Matcher) *MCPStdioProxy {
	return &MCPStdioProxy{
		mode:    mode,
		sink:    sink,
		matcher: matcher,
	}
}

// ProcessRecord records a request/response JSON-RPC pair and writes both through cleanly.
func (p *MCPStdioProxy) ProcessRecord(reqLine, respLine []byte) (types.CassetteEntry, error) {
	p.mu.Lock()
	p.stepSeq++
	stepIdx := p.stepSeq
	p.mu.Unlock()

	var msg JSONRPCMessage
	_ = json.Unmarshal(reqLine, &msg)
	fp, err := FingerprintRequest("mcp", "/stdio/"+msg.Method, reqLine, idToString(msg.ID))
	if err != nil {
		return types.CassetteEntry{}, err
	}
	entry := types.CassetteEntry{
		ID:            uuid.NewString(),
		StepIndex:     stepIdx,
		Protocol:      "mcp-stdio",
		Provider:      "mcp",
		Endpoint:      "/stdio/" + msg.Method,
		Method:        "JSONRPC",
		CanonicalHash: fp,
		ToolCallID:    idToString(msg.ID),
		RequestBody:   strings.TrimSpace(string(reqLine)),
		ResponseCode:  200,
		ResponseBody:  strings.TrimSpace(string(respLine)),
		CreatedAt:     time.Now().UTC(),
	}
	if p.sink != nil {
		if err := p.sink.PutCassette(entry); err != nil {
			return entry, err
		}
	}
	return entry, nil
}

// ReplayStream reads newline-delimited JSON-RPC requests from in and writes recorded responses to out.
func (p *MCPStdioProxy) ReplayStream(in io.Reader, out io.Writer) (int, error) {
	if p.matcher == nil {
		return 0, fmt.Errorf("mcp replay matcher is nil")
	}
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 64*1024), 4<<20)
	replayed := 0
	for scanner.Scan() {
		line := bytesTrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var msg JSONRPCMessage
		if err := json.Unmarshal(line, &msg); err != nil {
			return replayed, fmt.Errorf("invalid JSON-RPC line: %w", err)
		}
		p.mu.Lock()
		p.stepSeq++
		stepIdx := p.stepSeq
		p.mu.Unlock()

		fp, _ := FingerprintRequest("mcp", "/stdio/"+msg.Method, line, idToString(msg.ID))
		mr, err := p.matcher.Match(stepIdx, fp, idToString(msg.ID), "")
		if err != nil {
			return replayed, err
		}
		if _, err := io.WriteString(out, strings.TrimSpace(mr.Entry.ResponseBody)+"\n"); err != nil {
			return replayed, err
		}
		replayed++
	}
	return replayed, scanner.Err()
}

func idToString(id any) string {
	if id == nil {
		return ""
	}
	return fmt.Sprint(id)
}

func bytesTrimSpace(b []byte) []byte {
	return []byte(strings.TrimSpace(string(b)))
}
