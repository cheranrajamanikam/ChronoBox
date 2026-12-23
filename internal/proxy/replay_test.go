package proxy

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

func TestRecordAndZeroDollarReplaySSE(t *testing.T) {
	ssePayload := strings.Join([]string{
		`data: {"model":"gpt-4.1","choices":[{"delta":{"content":"Hello "}}]}`,
		``,
		`data: {"model":"gpt-4.1","choices":[{"delta":{"content":"ChronoBox"},"finish_reason":"stop"}],"usage":{"prompt_tokens":12,"completion_tokens":4}}`,
		``,
		`data: [DONE]`,
		``,
	}, "\n") + "\n"

	upstreamCalls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamCalls++
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, ssePayload)
	}))
	defer upstream.Close()

	store := &MemoryCassetteStore{}
	recProxy, err := NewRecordProxy(upstream.URL, "openai", store)
	if err != nil {
		t.Fatal(err)
	}
	recSrv := httptest.NewServer(recProxy)
	defer recSrv.Close()

	reqBody := `{"model":"gpt-4.1","stream":true,"messages":[{"role":"user","content":"ping"}]}`
	resp, err := http.Post(recSrv.URL+"/v1/chat/completions", "application/json", strings.NewReader(reqBody))
	if err != nil {
		t.Fatal(err)
	}
	gotRec, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	if string(gotRec) != ssePayload {
		t.Fatalf("recorded SSE body mismatch:\ngot:  %q\nwant: %q", string(gotRec), ssePayload)
	}
	entries := store.Entries()
	if len(entries) != 1 || !entries[0].IsStream || len(entries[0].SSEFrames) != 3 {
		t.Fatalf("unexpected cassette entries: %+v", entries)
	}
	entries[0].CostUSD = 0.042

	// Replay mode must hit $0 upstream calls and return bit-for-bit SSE.
	matcher := NewMatcher(entries, MatchHashFallback)
	repProxy := NewReplayProxy(matcher, "openai")
	repSrv := httptest.NewServer(repProxy)
	defer repSrv.Close()

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := http.Post(repSrv.URL+"/v1/chat/completions", "application/json", strings.NewReader(reqBody))
			if err != nil {
				t.Errorf("replay POST: %v", err)
				return
			}
			b, _ := io.ReadAll(r.Body)
			_ = r.Body.Close()
			if r.StatusCode != http.StatusOK {
				t.Errorf("expected 200, got %d", r.StatusCode)
			}
			if r.Header.Get("X-ChronoBox-Replay") != "true" {
				t.Errorf("missing replay header")
			}
			if string(b) != ssePayload {
				t.Errorf("replay SSE mismatch: %q", string(b))
			}
		}()
	}
	wg.Wait()

	if upstreamCalls != 1 {
		t.Fatalf("expected only 1 upstream call (during record), got %d", upstreamCalls)
	}
	if repProxy.CostSavedUSD() <= 0 {
		t.Fatalf("expected positive cost savings tracked during replay")
	}
}

func TestAnthropicAndGeminiSSEAdaptersAndPace(t *testing.T) {
	antFrames := []types.SSEFrame{
		{Data: `{"type":"message_start","message":{"model":"claude-sonnet-4","usage":{"input_tokens":50}}}`},
		{Data: `{"type":"content_block_delta","delta":{"type":"text_delta","text":"Fixed!"}}`},
		{Data: `{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":7}}`},
	}
	ant := ParseAnthropicSSE(antFrames)
	if ant.Text != "Fixed!" || ant.InputTokens != 50 || ant.OutputTokens != 7 {
		t.Fatalf("unexpected Anthropic summary: %+v", ant)
	}

	gemFrames := []types.SSEFrame{
		{Data: `{"modelVersion":"gemini-2.5-pro","candidates":[{"content":{"parts":[{"text":"OK"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":30,"candidatesTokenCount":5}}`},
	}
	gem := ParseGeminiSSE(gemFrames)
	if gem.Text != "OK" || gem.InputTokens != 30 || gem.OutputTokens != 5 {
		t.Fatalf("unexpected Gemini summary: %+v", gem)
	}

	pc := NewPaceController(types.PaceStepGated)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	go func() {
		time.Sleep(15 * time.Millisecond)
		pc.ReleaseNext()
	}()
	if err := pc.Wait(ctx, 100); err != nil {
		t.Fatalf("step-gated pace failed: %v", err)
	}
	_ = bytes.Buffer{}
}
