package metrics

import (
	"sync"
	"testing"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

func TestHistogramRegistryConcurrency(t *testing.T) {
	reg := NewRegistry()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 25; j++ {
				reg.RecordChat(float64(100+id*20+j), 128, 64)
				reg.RecordTool(float64(50 + j))
			}
		}(i)
	}
	wg.Wait()

	snaps := reg.Snapshots()
	opSnap := snaps[otel.MetricClientOperationDuration]
	if opSnap.Count != 200 {
		t.Fatalf("expected 200 chat ops, got %d", opSnap.Count)
	}
	if opSnap.P95 < opSnap.P50 {
		t.Fatalf("expected p95 >= p50, got p50=%f p95=%f", opSnap.P50, opSnap.P95)
	}
	tokSnap := snaps[otel.MetricClientTokenUsage]
	if tokSnap.Count != 400 {
		t.Fatalf("expected 400 token observations, got %d", tokSnap.Count)
	}
}

func TestLoopDetectorAndDeliberationRatio(t *testing.T) {
	now := time.Now().UTC()
	var spans []types.Span
	for i := 1; i <= 5; i++ {
		spans = append(spans, types.Span{
			StepIndex:     i,
			OperationName: otel.OpExecuteTool,
			StatusCode:    "ERROR",
			StartTime:     now.Add(time.Duration(i) * time.Second),
			Attributes: map[string]any{
				otel.AttrToolName:          "pytest",
				otel.AttrToolCallArguments: `{"path":"tests/test_api.py"}`,
			},
		})
	}
	spans = append(spans, types.Span{
		StepIndex:     6,
		OperationName: otel.OpChat,
		StatusCode:    "OK",
		StartTime:     now.Add(6 * time.Second),
	})

	rep := AnalyzeAgentSpans(spans)
	if !rep.LoopDetected {
		t.Fatalf("expected retry loop to be detected")
	}
	if rep.Classification != "retry-storm" {
		t.Fatalf("expected retry-storm classification, got %s", rep.Classification)
	}
	if rep.MaxConsecutiveErrors != 5 {
		t.Fatalf("expected 5 consecutive errors, got %d", rep.MaxConsecutiveErrors)
	}
	if rep.WastedCallsEstimate != 4 {
		t.Fatalf("expected 4 wasted calls, got %d", rep.WastedCallsEstimate)
	}
}
