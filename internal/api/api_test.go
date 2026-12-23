package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/cheranrajamanikam/ChronoBox/internal/bundle"
	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

func createTestBundle(t *testing.T) *bundle.Reader {
	t.Helper()
	path := filepath.Join(t.TempDir(), "api-demo.cbox")
	now := time.Now().UTC()
	w, err := bundle.Create(path, types.BundleMeta{
		ID:              "api-demo",
		Title:           "API Demo OOM",
		Description:     "OOM test bundle for REST & WS integration tests.",
		AgentName:       "etl-agent",
		Model:           "gpt-4.1",
		Provider:        "openai",
		FailureCategory: "oom",
		Severity:        "critical",
		CrashStep:       2,
		MemoryLimitMB:   512,
		RecommendedFix:  "Enable chunked pandas read_csv.",
		CreatedAt:       now,
	})
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 2; i++ {
		st := types.Step{
			Index:        i,
			Timestamp:    now.Add(time.Duration(i) * time.Second),
			Operation:    "execute_tool",
			AgentName:    "etl-agent",
			Model:        "gpt-4.1",
			PromptHash:   bundle.HashBytes([]byte("p")),
			ToolName:     "python",
			Status:       "ok",
			InputTokens:  300,
			OutputTokens: 100,
			MemoryMB:     float64(256 * i),
			CostUSD:      0.04,
		}
		if i == 2 {
			st.Status = "oom_killed"
			st.ExitCode = 137
			st.OOMKilled = true
			st.ErrorMessage = "OOMKilled at 512MB"
		}
		sp := types.Span{
			TraceID:       "4bf92f3577b34da6a3ce929d0e0e4736",
			SpanID:        "00f067aa0ba902b" + string(rune('0'+i)),
			StepIndex:     i,
			Name:          "execute_tool python",
			OperationName: "execute_tool",
			Kind:          "CLIENT",
			StartTime:     st.Timestamp,
			EndTime:       st.Timestamp.Add(150 * time.Millisecond),
			DurationMS:    150,
			StatusCode:    "OK",
		}
		ex := types.ExecRecord{StepIndex: i, Timestamp: st.Timestamp, Command: "python", Stdout: "ok\n", TraceID: sp.TraceID, SpanID: sp.SpanID}
		if _, err := w.AppendStep(st, []types.Span{sp}, []types.ExecRecord{ex}, nil, nil, &types.TelemetrySample{
			StepIndex: i, Timestamp: st.Timestamp, RSSMB: st.MemoryMB, CgroupCurrent: st.MemoryMB, CgroupLimit: 512,
		}); err != nil {
			_ = w.Close()
			t.Fatal(err)
		}
	}
	_ = w.Close()
	r, err := bundle.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestEndToEndRESTAndWebSocketAPI(t *testing.T) {
	reg := NewBundleRegistry(t.TempDir())
	defer reg.Close()
	if err := reg.Register(createTestBundle(t)); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(NewServer(reg))
	defer srv.Close()

	// Connect WebSocket client first.
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws/live"
	wsConn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("ws dial: %v", err)
	}
	defer wsConn.Close()
	_ = wsConn.SetReadDeadline(time.Now().Add(3 * time.Second))
	var welcome WSEvent
	if err := wsConn.ReadJSON(&welcome); err != nil || welcome.Type != "connected" {
		t.Fatalf("expected connected WS event, got %+v err=%v", welcome, err)
	}

	// Health & list bundles.
	resp, err := http.Get(srv.URL + "/api/v1/bundles")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /bundles failed: %v", err)
	}
	_ = resp.Body.Close()

	// Merkle verify.
	vResp, err := http.Get(srv.URL + "/api/v1/bundles/api-demo/verify")
	if err != nil || vResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /verify failed: %v", err)
	}
	var audit bundle.TamperAuditReport
	_ = json.NewDecoder(vResp.Body).Decode(&audit)
	_ = vResp.Body.Close()
	if !audit.Report.Valid {
		t.Fatalf("expected valid Merkle report, got %+v", audit.Report)
	}

	// Steps & spans & telemetry.
	for _, ep := range []string{"/steps", "/spans", "/exec", "/fs-diff", "/telemetry"} {
		r, err := http.Get(srv.URL + "/api/v1/bundles/api-demo" + ep)
		if err != nil || r.StatusCode != http.StatusOK {
			t.Fatalf("GET %s failed: err=%v", ep, err)
		}
		_ = r.Body.Close()
	}

	// Replay triggers WS events.
	repResp, err := http.Post(srv.URL+"/api/v1/bundles/api-demo/replay", "application/json", strings.NewReader(`{"pace":"instant"}`))
	if err != nil || repResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /replay failed: %v", err)
	}
	_ = repResp.Body.Close()

	var wsEv WSEvent
	if err := wsConn.ReadJSON(&wsEv); err != nil || !strings.HasPrefix(wsEv.Type, "replay.") {
		t.Fatalf("expected replay WS event, got %+v err=%v", wsEv, err)
	}

	// Fork & postmortem.
	forkBody := `{"fork_step":1,"label":"chunk-fix","patches":[{"type":"prompt","message_append":"chunksize=50000"}]}`
	fResp, err := http.Post(srv.URL+"/api/v1/bundles/api-demo/fork", "application/json", bytes.NewBufferString(forkBody))
	if err != nil || fResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /fork failed: %v", err)
	}
	var fr types.ForkResult
	_ = json.NewDecoder(fResp.Body).Decode(&fr)
	_ = fResp.Body.Close()
	if fr.Outcome != "resolved" {
		t.Fatalf("expected resolved fork outcome, got %+v", fr)
	}

	pmResp, err := http.Get(srv.URL + "/api/v1/bundles/api-demo/postmortem")
	if err != nil || pmResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /postmortem failed: %v", err)
	}
	pmBytes, _ := io.ReadAll(pmResp.Body)
	_ = pmResp.Body.Close()
	if !strings.Contains(string(pmBytes), "Verified Time-Travel Fork Fix") {
		t.Fatalf("postmortem missing fork section:\n%s", string(pmBytes))
	}
}
