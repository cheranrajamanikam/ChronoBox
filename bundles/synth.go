package bundles

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/internal/bundle"
	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
	"github.com/cheranrajamanikam/ChronoBox/internal/sandbox"
	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// ScenarioSpec defines a deterministic multi-step agent crash scenario.
type ScenarioSpec struct {
	ID              string
	Title           string
	Description     string
	AgentName       string
	Model           string
	Provider        string
	FailureCategory string
	Severity        string
	StepCount       int
	CrashStep       int
	DivergenceStep  int
	MemoryLimitMB   float64
	PeakMemoryMB    float64
	ExitStatus      string
	RecommendedFix  string
	Tags            []string
	FilePath        string
	BaseFile        string
	MutatedFile     string
	MutateAtStep    int
	CrashCommand    string
	CrashArgs       []string
	CrashStdout     string
	CrashStderr     string
	CrashExitCode   int
	OOMAtCrash      bool
	TransferTarget  string
	ExceptionType   string
	ExceptionMsg    string
	SystemPrompt    string
	StepSummaryFn   func(step int) (op, tool, inSum, outSum string, inTok, outTok int, memMB float64, cost float64)
}

// SynthesizeBundle writes a complete, cryptographically verified .cbox SQLite file to outPath.
func SynthesizeBundle(spec ScenarioSpec, outPath string) (types.BundleMeta, error) {
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return types.BundleMeta{}, err
	}
	_ = os.Remove(outPath)

	baseTime := time.Date(2026, 12, 10, 14, 0, 0, 0, time.UTC)
	traceID := deterministicHex("trace:"+spec.ID, 32)
	rootSpanID := deterministicHex("root:"+spec.ID, 16)

	w, err := bundle.Create(outPath, types.BundleMeta{
		ID:              spec.ID,
		Title:           spec.Title,
		Description:     spec.Description,
		AgentName:       spec.AgentName,
		Model:           spec.Model,
		Provider:        spec.Provider,
		FailureCategory: spec.FailureCategory,
		Severity:        spec.Severity,
		StepCount:       spec.StepCount,
		CrashStep:       spec.CrashStep,
		PeakMemoryMB:    spec.PeakMemoryMB,
		MemoryLimitMB:   spec.MemoryLimitMB,
		ExitStatus:      spec.ExitStatus,
		RecommendedFix:  spec.RecommendedFix,
		Tags:            spec.Tags,
		CreatedAt:       baseTime,
	})
	if err != nil {
		return types.BundleMeta{}, err
	}

	cas := bundle.NewBlobStore(w.DB())
	curFileContent := spec.BaseFile
	baseHash, _ := cas.Put([]byte(curFileContent))
	fileHash := baseHash

	for i := 1; i <= spec.StepCount; i++ {
		ts := baseTime.Add(time.Duration(i) * 1400 * time.Millisecond)
		op, tool, inSum, outSum, inTok, outTok, memMB, cost := spec.StepSummaryFn(i)
		spanID := deterministicHex(fmt.Sprintf("span:%s:%d", spec.ID, i), 16)
		tp := fmt.Sprintf("00-%s-%s-01", traceID, spanID)

		isCrash := i == spec.CrashStep
		isDiv := i == spec.DivergenceStep
		exitCode := 0
		status := "ok"
		errMsg := ""
		oom := false
		if isCrash {
			exitCode = spec.CrashExitCode
			status = "failed"
			if spec.OOMAtCrash {
				status = "oom_killed"
				oom = true
			}
			errMsg = spec.ExceptionMsg
		}

		var diffs []types.FileDiff
		if i == spec.MutateAtStep && spec.FilePath != "" {
			oldContent := curFileContent
			curFileContent = spec.MutatedFile
			newHash, _ := cas.Put([]byte(curFileContent))
			fileHash = newHash
			df := sandbox.ComputeLineDiff(i, spec.FilePath, oldContent, curFileContent)
			df.OldHash = baseHash
			df.NewHash = newHash
			diffs = append(diffs, df)
		}

		entries := []types.FSEntry{
			{Path: spec.FilePath, Size: int64(len(curFileContent)), Mode: 0o644, SHA256: fileHash},
		}
		if spec.FilePath == "" {
			entries = nil
		}
		snap := types.FSManifest{
			StepIndex: i,
			RootHash:  bundle.ComputeFSRoot(entries),
			Entries:   entries,
		}

		attrs := map[string]any{
			otel.AttrOperationName:     op,
			otel.AttrProviderName:      spec.Provider,
			otel.AttrRequestModel:      spec.Model,
			otel.AttrAgentName:         spec.AgentName,
			otel.AttrUsageInputTokens:  inTok,
			otel.AttrUsageOutputTokens: outTok,
			"chronobox.step.index":     i,
		}
		if tool != "" {
			attrs[otel.AttrToolName] = tool
			attrs[otel.AttrToolType] = otel.ToolTypeCommand
			attrs[otel.AttrToolCallID] = fmt.Sprintf("call_%s_%02d", spec.ID[:6], i)
		}
		if spec.TransferTarget != "" && op == otel.OpExecuteTool && i%3 == 0 {
			attrs[otel.AttrTransferTarget] = spec.TransferTarget
		}
		var events []types.SpanEvent
		spanStatus := "OK"
		if isCrash {
			spanStatus = "ERROR"
			events = append(events, types.SpanEvent{
				Name:      otel.EventToolException,
				Timestamp: ts.Add(850 * time.Millisecond),
				Attributes: map[string]any{
					otel.AttrExceptionType:    spec.ExceptionType,
					otel.AttrExceptionMessage: spec.ExceptionMsg,
					otel.AttrExceptionEscaped: true,
				},
			})
		}

		sp := types.Span{
			TraceID:       traceID,
			SpanID:        spanID,
			ParentSpanID:  rootSpanID,
			StepIndex:     i,
			Name:          fmt.Sprintf("%s %s", op, tool),
			OperationName: op,
			Kind:          "CLIENT",
			StartTime:     ts,
			EndTime:       ts.Add(920 * time.Millisecond),
			DurationMS:    920,
			StatusCode:    spanStatus,
			StatusMessage: errMsg,
			Attributes:    attrs,
			Events:        events,
		}
		if i == 1 {
			sp.ParentSpanID = ""
			sp.SpanID = rootSpanID
			sp.Kind = "INTERNAL"
			sp.Name = "invoke_agent " + spec.AgentName
			sp.OperationName = otel.OpInvokeAgent
			sp.Attributes[otel.AttrOperationName] = otel.OpInvokeAgent
			sp.Attributes[otel.AttrSystemInstructions] = spec.SystemPrompt
		}

		stdout := fmt.Sprintf("\x1b[32m[step %02d]\x1b[0m %s completed cleanly\n", i, tool)
		stderr := ""
		cmd := "agent-step"
		args := []string{tool}
		if isCrash {
			cmd = spec.CrashCommand
			args = spec.CrashArgs
			stdout = spec.CrashStdout
			stderr = spec.CrashStderr
		}

		ex := types.ExecRecord{
			StepIndex:   i,
			Timestamp:   ts,
			Command:     cmd,
			Args:        args,
			Cwd:         "/workspace",
			Stdout:      stdout,
			Stderr:      stderr,
			ExitCode:    exitCode,
			DurationMS:  920,
			TraceID:     traceID,
			SpanID:      sp.SpanID,
			TraceParent: tp,
			OOMKilled:   oom,
			RSSPeakMB:   memMB,
		}

		tel := &types.TelemetrySample{
			StepIndex:     i,
			Timestamp:     ts,
			RSSMB:         memMB,
			CgroupCurrent: memMB,
			CgroupLimit:   spec.MemoryLimitMB,
			CPUPercent:    clampCPU(24.0 + float64(i)*1.8),
			OOMEvents:     boolInt(oom),
			OOMKills:      boolInt(oom),
		}

		st := types.Step{
			Index:          i,
			Timestamp:      ts,
			Operation:      sp.OperationName,
			AgentName:      spec.AgentName,
			Model:          spec.Model,
			PromptHash:     deterministicHex(fmt.Sprintf("prompt:%s:%d:%s", spec.ID, i, inSum), 64),
			SystemPrompt:   spec.SystemPrompt,
			InputSummary:   inSum,
			OutputSummary:  outSum,
			ToolName:       tool,
			ToolCallID:     fmt.Sprintf("call_%s_%02d", spec.ID[:6], i),
			ToolArgsJSON:   fmt.Sprintf(`{"step":%d,"tool":%q}`, i, tool),
			ExitCode:       exitCode,
			Status:         status,
			ErrorMessage:   errMsg,
			InputTokens:    inTok,
			OutputTokens:   outTok,
			DurationMS:     920,
			MemoryMB:       memMB,
			CPUPercent:     tel.CPUPercent,
			OOMKilled:      oom,
			FSRoot:         snap.RootHash,
			TraceID:        traceID,
			SpanID:         sp.SpanID,
			IsDivergence:   isDiv,
			DivergenceNote: divNote(isDiv, spec.FailureCategory),
			FinishReason:   "stop",
			CostUSD:        cost,
		}
		if _, err := w.AppendStep(st, []types.Span{sp}, []types.ExecRecord{ex}, diffs, &snap, tel); err != nil {
			_ = w.Close()
			return types.BundleMeta{}, err
		}

		if err := w.PutCassette(types.CassetteEntry{
			ID:            fmt.Sprintf("%s-cas-%02d", spec.ID, i),
			StepIndex:     i,
			Protocol:      spec.Provider,
			Provider:      spec.Provider,
			Model:         spec.Model,
			Endpoint:      "/v1/chat/completions",
			Method:        "POST",
			CanonicalHash: st.PromptHash,
			ToolCallID:    st.ToolCallID,
			RequestBody:   fmt.Sprintf(`{"model":%q,"step":%d}`, spec.Model, i),
			ResponseCode:  200,
			ResponseBody:  outSum,
			InputTokens:   inTok,
			OutputTokens:  outTok,
			LatencyMS:     920,
			CostUSD:       cost,
			CreatedAt:     ts,
		}); err != nil {
			_ = w.Close()
			return types.BundleMeta{}, err
		}
	}

	if err := w.Close(); err != nil {
		return types.BundleMeta{}, err
	}
	r, err := bundle.Open(outPath)
	if err != nil {
		return types.BundleMeta{}, err
	}
	defer r.Close()
	return r.Meta()
}

func deterministicHex(seed string, n int) string {
	sum := sha256.Sum256([]byte(seed))
	h := hex.EncodeToString(sum[:])
	if n <= len(h) {
		return h[:n]
	}
	return h
}

func clampCPU(v float64) float64 {
	if v > 98.5 {
		return 98.5
	}
	return float64(int(v*10)) / 10
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func divNote(isDiv bool, cat string) string {
	if !isDiv {
		return ""
	}
	return "first divergence signal (" + cat + ")"
}
