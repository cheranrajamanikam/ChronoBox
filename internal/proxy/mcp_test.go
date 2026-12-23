package proxy

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMCPStdioRecordAndReplay(t *testing.T) {
	store := &MemoryCassetteStore{}
	rec := NewMCPStdioProxy(MCPModeRecord, store, nil)

	reqLine := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"read_file","arguments":{"path":"config.yaml"}}}`
	respLine := `{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"workers: 4"}]}}`
	if _, err := rec.ProcessRecord([]byte(reqLine), []byte(respLine)); err != nil {
		t.Fatalf("ProcessRecord: %v", err)
	}

	matcher := NewMatcher(store.Entries(), MatchHashFallback)
	rep := NewMCPStdioProxy(MCPModeReplay, nil, matcher)
	var out bytes.Buffer
	n, err := rep.ReplayStream(strings.NewReader(reqLine+"\n"), &out)
	if err != nil {
		t.Fatalf("ReplayStream: %v", err)
	}
	if n != 1 {
		t.Fatalf("expected 1 replayed MCP message, got %d", n)
	}
	if strings.TrimSpace(out.String()) != respLine {
		t.Fatalf("replayed MCP mismatch:\ngot:  %s\nwant: %s", out.String(), respLine)
	}
}

func TestMCPHTTPRecordAndReplaySSE(t *testing.T) {
	sse := "event: message\ndata: {\"jsonrpc\":\"2.0\",\"id\":7,\"result\":{\"ok\":true}}\n\n"
	upstreamCalls := 0
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamCalls++
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, sse)
	}))
	defer up.Close()

	store := &MemoryCassetteStore{}
	rec := httptest.NewServer(NewMCPHTTPProxy(MCPModeRecord, up.URL, store, nil))
	defer rec.Close()

	body := `{"jsonrpc":"2.0","id":7,"method":"tools/list","params":{}}`
	resp, err := http.Post(rec.URL+"/mcp", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if string(got) != sse {
		t.Fatalf("record SSE mismatch: %q", string(got))
	}

	matcher := NewMatcher(store.Entries(), MatchHashFallback)
	rep := httptest.NewServer(NewMCPHTTPProxy(MCPModeReplay, "", nil, matcher))
	defer rep.Close()

	r2, err := http.Post(rep.URL+"/mcp", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	got2, _ := io.ReadAll(r2.Body)
	_ = r2.Body.Close()
	if r2.Header.Get("X-ChronoBox-MCP-Replay") != "true" {
		t.Fatalf("expected MCP replay header")
	}
	if string(got2) != sse {
		t.Fatalf("replay SSE mismatch: %q", string(got2))
	}
	if upstreamCalls != 1 {
		t.Fatalf("expected 1 upstream call, got %d", upstreamCalls)
	}
}
