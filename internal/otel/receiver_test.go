package otel

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

func TestReceiverConcurrentIngestionAndGracefulShutdown(t *testing.T) {
	var (
		mu       sync.Mutex
		captured []types.Span
	)
	rec := NewReceiver(ReceiverConfig{
		Addr:          "127.0.0.1:0",
		MaxBatchSize:  4,
		FlushInterval: 25 * time.Millisecond,
		Handler: func(spans []types.Span) {
			mu.Lock()
			captured = append(captured, spans...)
			mu.Unlock()
		},
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := rec.Start(ctx); err != nil {
		t.Fatalf("receiver.Start: %v", err)
	}

	payload := []byte(`{
		"resourceSpans": [{
			"resource": {"attributes": [{"key": "service.name", "value": {"stringValue": "demo-agent"}}]},
			"scopeSpans": [{
				"scope": {"name": "chronobox"},
				"spans": [
					{
						"traceId": "4bf92f3577b34da6a3ce929d0e0e4736",
						"spanId": "00f067aa0ba902b7",
						"name": "invoke_agent planner",
						"kind": "SPAN_KIND_INTERNAL",
						"startTimeUnixNano": "1700000000000000000",
						"endTimeUnixNano": "1700000000500000000",
						"attributes": [
							{"key": "gen_ai.operation.name", "value": {"stringValue": "invoke_agent"}},
							{"key": "gen_ai.agent.name", "value": {"stringValue": "planner"}},
							{"key": "chronobox.step.index", "value": {"intValue": "1"}}
						],
						"status": {"code": "STATUS_CODE_OK"}
					},
					{
						"traceId": "4bf92f3577b34da6a3ce929d0e0e4736",
						"spanId": "11f067aa0ba902b8",
						"parentSpanId": "00f067aa0ba902b7",
						"name": "execute_tool run_cmd",
						"kind": "SPAN_KIND_CLIENT",
						"startTimeUnixNano": "1700000000100000000",
						"endTimeUnixNano": "1700000000400000000",
						"attributes": [
							{"key": "gen_ai.operation.name", "value": {"stringValue": "execute_tool"}},
							{"key": "gen_ai.tool.name", "value": {"stringValue": "run_cmd"}},
							{"key": "gen_ai.transfer.target.name", "value": {"stringValue": "worker-agent"}},
							{"key": "gen_ai.tool.command.name", "value": {"stringValue": "pytest"}},
							{"key": "gen_ai.usage.input_tokens", "value": {"intValue": "120"}},
							{"key": "gen_ai.usage.output_tokens", "value": {"intValue": "45"}},
							{"key": "chronobox.step.index", "value": {"intValue": "2"}}
						],
						"events": [{
							"name": "gen_ai.execute_tool.exception",
							"timeUnixNano": "1700000000350000000",
							"attributes": [
								{"key": "exception.type", "value": {"stringValue": "MemoryError"}},
								{"key": "exception.message", "value": {"stringValue": "cgroup OOM killed"}},
								{"key": "exception.escaped", "value": {"boolValue": true}}
							]
						}],
						"status": {"code": 2, "message": "OOMKilled"}
					}
				]
			}]
		}]
	}`)

	url := "http://" + rec.Addr() + "/v1/traces"
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp, err := client.Post(url, "application/json", bytes.NewReader(payload))
			if err != nil {
				t.Errorf("POST /v1/traces failed: %v", err)
				return
			}
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Errorf("expected 200, got %d", resp.StatusCode)
			}
		}()
	}
	wg.Wait()

	shutCtx, shutCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer shutCancel()
	if err := rec.Shutdown(shutCtx); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	received, flushed, dropped := rec.Stats()
	if received != 12 || flushed != 12 || dropped != 0 {
		t.Fatalf("unexpected stats: received=%d flushed=%d dropped=%d", received, flushed, dropped)
	}

	mu.Lock()
	spans := append([]types.Span(nil), captured[:2]...)
	mu.Unlock()

	tree := NormalizeSpans(spans)
	if len(tree.Roots) != 1 || len(tree.Roots[0].Children) != 1 {
		t.Fatalf("expected 1 root with 1 child, got %d roots", len(tree.Roots))
	}
	if tree.TotalInputTok != 120 || tree.TotalOutputTok != 45 {
		t.Fatalf("unexpected token totals: in=%d out=%d", tree.TotalInputTok, tree.TotalOutputTok)
	}
	transfers := ExtractAgentTransfers(spans)
	if len(transfers) != 1 || transfers[0].TargetAgent != "worker-agent" {
		t.Fatalf("expected 1 agent transfer to worker-agent, got %+v", transfers)
	}
	cmds := RefineCommandSpans(spans)
	if len(cmds) != 1 || cmds[0].Command != "pytest" {
		t.Fatalf("expected 1 command span pytest, got %+v", cmds)
	}
	exs := ExtractToolExceptions(spans)
	if len(exs) != 1 || exs[0].Type != "MemoryError" || !exs[0].Escaped {
		t.Fatalf("expected MemoryError escaped exception, got %+v", exs)
	}
}
