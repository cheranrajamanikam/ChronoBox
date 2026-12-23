package chronoboxsdk

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"

	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
)

func TestGoSDKPropagationAndTransport(t *testing.T) {
	tp, err := otel.NewTraceParent()
	if err != nil {
		t.Fatal(err)
	}
	ctx := WithTraceParent(context.Background(), tp)
	gotTP, ok := TraceParentFromContext(ctx)
	if !ok || gotTP != tp {
		t.Fatalf("context traceparent mismatch: got %+v ok=%v", gotTP, ok)
	}

	cmd := exec.Command("echo", "ok")
	PropagateToCmd(ctx, cmd, otel.Baggage{"agent": "demo"})
	found := false
	for _, kv := range cmd.Env {
		if strings.HasPrefix(kv, "TRACEPARENT="+tp.Format()) {
			found = true
		}
	}
	if !found {
		t.Fatalf("TRACEPARENT missing from cmd.Env: %v", cmd.Env)
	}

	var gotHeader, gotStep string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("traceparent")
		gotStep = r.Header.Get("X-ChronoBox-Step")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := &http.Client{Transport: &ReplayHTTPTransport{}}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL, nil)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if gotHeader != tp.Format() || gotStep != "1" {
		t.Fatalf("unexpected headers: traceparent=%q step=%q", gotHeader, gotStep)
	}

	var calls int
	wrapped := ToolRecorderMiddleware("shell", func(ev ToolCallEvent) {
		calls++
	}, func(args string) (string, error) {
		return "ok:" + args, nil
	})
	out, err := wrapped(`{"cmd":"ls"}`)
	if err != nil || calls != 1 || !strings.HasPrefix(out, "ok:") {
		t.Fatalf("unexpected tool middleware result: out=%q calls=%d err=%v", out, calls, err)
	}
}
