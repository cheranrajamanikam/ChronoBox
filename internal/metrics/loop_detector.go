package metrics

import (
	"fmt"
	"sort"

	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// LoopFinding describes a detected repeating tool or inference retry cycle.
type LoopFinding struct {
	Signature    string `json:"signature"`
	StartStep    int    `json:"start_step"`
	EndStep      int    `json:"end_step"`
	Repetitions  int    `json:"repetitions"`
	Severity     string `json:"severity"` // "warning" | "critical"
	Description  string `json:"description"`
}

// LoopReport summarizes loop risk and deliberation-to-action efficiency.
type LoopReport struct {
	InferenceCalls         int           `json:"inference_calls"`
	ToolCalls              int           `json:"tool_calls"`
	DeliberationRatio      float64       `json:"deliberation_ratio"`
	MaxConsecutiveErrors   int           `json:"max_consecutive_errors"`
	LoopDetected           bool          `json:"loop_detected"`
	Findings               []LoopFinding `json:"findings,omitempty"`
	WastedCallsEstimate    int           `json:"wasted_calls_estimate"`
	Classification         string        `json:"classification"` // "balanced" | "deliberation-heavy" | "retry-storm"
}

// AnalyzeAgentSpans computes deliberation ratios and detects repeating tool/error loops.
func AnalyzeAgentSpans(spans []types.Span) LoopReport {
	ordered := make([]types.Span, len(spans))
	copy(ordered, spans)
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].StepIndex != ordered[j].StepIndex {
			return ordered[i].StepIndex < ordered[j].StepIndex
		}
		return ordered[i].StartTime.Before(ordered[j].StartTime)
	})

	var report LoopReport
	var seq []string
	var seqSteps []int
	consecutiveErr := 0

	for _, s := range ordered {
		op := s.OperationName
		if op == "" && s.Attributes != nil {
			if v, ok := s.Attributes[otel.AttrOperationName].(string); ok {
				op = v
			}
		}
		switch op {
		case otel.OpChat:
			report.InferenceCalls++
		case otel.OpExecuteTool:
			report.ToolCalls++
			tool := attrStr(s.Attributes, otel.AttrToolName)
			args := attrStr(s.Attributes, otel.AttrToolCallArguments)
			sig := tool + ":" + args
			seq = append(seq, sig)
			seqSteps = append(seqSteps, s.StepIndex)
		}

		if s.StatusCode == "ERROR" {
			consecutiveErr++
			if consecutiveErr > report.MaxConsecutiveErrors {
				report.MaxConsecutiveErrors = consecutiveErr
			}
		} else {
			consecutiveErr = 0
		}
	}

	denom := report.ToolCalls
	if denom == 0 {
		denom = 1
	}
	report.DeliberationRatio = float64(report.InferenceCalls) / float64(denom)

	// Detect consecutive identical tool calls (run length >= 3).
	i := 0
	for i < len(seq) {
		j := i + 1
		for j < len(seq) && seq[j] == seq[i] {
			j++
		}
		run := j - i
		if run >= 3 {
			sev := "warning"
			if run >= 5 {
				sev = "critical"
			}
			report.LoopDetected = true
			report.WastedCallsEstimate += run - 1
			report.Findings = append(report.Findings, LoopFinding{
				Signature:   seq[i],
				StartStep:   seqSteps[i],
				EndStep:     seqSteps[j-1],
				Repetitions: run,
				Severity:    sev,
				Description: fmt.Sprintf("identical tool call repeated %d times consecutively", run),
			})
		}
		i = j
	}

	// Detect alternating 2-step retry cycles (A, B, A, B, A, B).
	if !report.LoopDetected && len(seq) >= 6 {
		for idx := 0; idx <= len(seq)-6; idx++ {
			a, b := seq[idx], seq[idx+1]
			if a != b && seq[idx+2] == a && seq[idx+3] == b && seq[idx+4] == a && seq[idx+5] == b {
				report.LoopDetected = true
				report.WastedCallsEstimate += 4
				report.Findings = append(report.Findings, LoopFinding{
					Signature:   a + " <-> " + b,
					StartStep:   seqSteps[idx],
					EndStep:     seqSteps[idx+5],
					Repetitions: 3,
					Severity:    "warning",
					Description: "alternating 2-tool retry cycle detected",
				})
				break
			}
		}
	}

	switch {
	case report.LoopDetected || report.MaxConsecutiveErrors >= 4:
		report.Classification = "retry-storm"
	case report.DeliberationRatio >= 2.5:
		report.Classification = "deliberation-heavy"
	default:
		report.Classification = "balanced"
	}
	return report
}

func attrStr(m map[string]any, k string) string {
	if m == nil {
		return ""
	}
	if s, ok := m[k].(string); ok {
		return s
	}
	return ""
}
