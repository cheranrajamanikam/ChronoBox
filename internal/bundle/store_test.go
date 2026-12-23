package bundle

import (
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

func TestSQLiteBundlePersistenceAndConcurrentReads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.cbox")
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	w, err := Create(path, types.BundleMeta{
		ID:              "unit-test-bundle",
		Title:           "Unit Test Bundle",
		AgentName:       "planner",
		Model:           "gpt-4.1",
		Provider:        "openai",
		FailureCategory: "oom",
		Severity:        "critical",
		CrashStep:       3,
		MemoryLimitMB:   512,
		CreatedAt:       now,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	for i := 1; i <= 3; i++ {
		spans := []types.Span{{
			TraceID:       "4bf92f3577b34da6a3ce929d0e0e4736",
			SpanID:        "00f067aa0ba902b" + string(rune('0'+i)),
			StepIndex:     i,
			Name:          "execute_tool step",
			OperationName: "execute_tool",
			Kind:          "CLIENT",
			StartTime:     now.Add(time.Duration(i) * time.Second),
			EndTime:       now.Add(time.Duration(i)*time.Second + 250*time.Millisecond),
			DurationMS:    250,
			StatusCode:    "OK",
			Attributes:    map[string]any{"gen_ai.tool.name": "shell"},
		}}
		execs := []types.ExecRecord{{
			StepIndex:  i,
			Timestamp:  now.Add(time.Duration(i) * time.Second),
			Command:    "python",
			Args:       []string{"etl.py"},
			Cwd:        "/work",
			Stdout:     "chunk ok\n",
			ExitCode:   0,
			DurationMS: 210,
			TraceID:    spans[0].TraceID,
			SpanID:     spans[0].SpanID,
		}}
		step := types.Step{
			Index:        i,
			Timestamp:    now.Add(time.Duration(i) * time.Second),
			Operation:    "execute_tool",
			AgentName:    "planner",
			Model:        "gpt-4.1",
			PromptHash:   HashBytes([]byte("prompt-" + string(rune('0'+i)))),
			InputSummary: "run etl",
			Status:       "ok",
			InputTokens:  100,
			OutputTokens: 50,
			DurationMS:   250,
			MemoryMB:     float64(128 * i),
			TraceID:      spans[0].TraceID,
			SpanID:       spans[0].SpanID,
			CostUSD:      0.01,
		}
		if i == 3 {
			step.Status = "oom_killed"
			step.ExitCode = 137
			step.OOMKilled = true
		}
		if _, err := w.AppendStep(step, spans, execs, nil, nil, &types.TelemetrySample{
			StepIndex:     i,
			Timestamp:     step.Timestamp,
			RSSMB:         step.MemoryMB,
			CgroupCurrent: step.MemoryMB,
			CgroupLimit:   512,
		}); err != nil {
			_ = w.Close()
			t.Fatalf("AppendStep(%d): %v", i, err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatalf("Close writer: %v", err)
	}

	r, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer func() { _ = r.Close() }()

	meta, err := r.Meta()
	if err != nil {
		t.Fatalf("Meta: %v", err)
	}
	if meta.StepCount != 3 || meta.TotalTokens != 450 {
		t.Fatalf("unexpected meta: %+v", meta)
	}

	var wg sync.WaitGroup
	for g := 0; g < 6; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			steps, err := r.Steps(2, 3)
			if err != nil || len(steps) != 2 {
				t.Errorf("Steps(2,3) got len=%d err=%v", len(steps), err)
			}
			spans, err := r.Spans(SpanFilter{OperationName: "execute_tool", ToolName: "shell"})
			if err != nil || len(spans) != 3 {
				t.Errorf("Spans filter got len=%d err=%v", len(spans), err)
			}
			tel, err := r.Telemetry()
			if err != nil || len(tel) != 3 {
				t.Errorf("Telemetry got len=%d err=%v", len(tel), err)
			}
		}()
	}
	wg.Wait()
}
