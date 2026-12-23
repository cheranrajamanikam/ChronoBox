package otel

import (
	"fmt"
	"strings"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// TransferEdge captures an agent-as-a-tool handoff recorded via gen_ai.transfer.target.name.
type TransferEdge struct {
	SpanID       string  `json:"span_id"`
	ParentSpanID string  `json:"parent_span_id,omitempty"`
	StepIndex    int     `json:"step_index"`
	SourceAgent  string  `json:"source_agent"`
	TargetAgent  string  `json:"target_agent"`
	ToolName     string  `json:"tool_name,omitempty"`
	DurationMS   float64 `json:"duration_ms"`
	StatusCode   string  `json:"status_code"`
}

// CommandExecutionInfo holds structured command-execution attributes extracted from an execute_tool span.
type CommandExecutionInfo struct {
	SpanID    string   `json:"span_id"`
	TraceID   string   `json:"trace_id"`
	StepIndex int      `json:"step_index"`
	Command   string   `json:"command"`
	Args      []string `json:"args,omitempty"`
	Cwd       string   `json:"cwd,omitempty"`
	ExitCode  int      `json:"exit_code"`
	HasExit   bool     `json:"has_exit"`
}

// ExtractAgentTransfers returns all agent-as-a-tool handoff edges across the given spans.
func ExtractAgentTransfers(spans []types.Span) []TransferEdge {
	var edges []TransferEdge
	for _, s := range spans {
		if s.Attributes == nil {
			continue
		}
		target, _ := s.Attributes[AttrTransferTarget].(string)
		if target == "" {
			continue
		}
		source, _ := s.Attributes[AttrAgentName].(string)
		if source == "" {
			source = "root-agent"
		}
		toolName, _ := s.Attributes[AttrToolName].(string)
		edges = append(edges, TransferEdge{
			SpanID:       s.SpanID,
			ParentSpanID: s.ParentSpanID,
			StepIndex:    s.StepIndex,
			SourceAgent:  source,
			TargetAgent:  target,
			ToolName:     toolName,
			DurationMS:   s.DurationMS,
			StatusCode:   s.StatusCode,
		})
	}
	return edges
}

// RefineCommandSpans extracts command-execution metadata from execute_tool spans.
func RefineCommandSpans(spans []types.Span) []CommandExecutionInfo {
	var infos []CommandExecutionInfo
	for _, s := range spans {
		if s.OperationName != OpExecuteTool && attrString(s.Attributes, AttrOperationName) != OpExecuteTool {
			continue
		}
		cmd := attrString(s.Attributes, AttrCommandName)
		toolType := attrString(s.Attributes, AttrToolType)
		if cmd == "" && toolType != ToolTypeCommand {
			continue
		}
		if cmd == "" {
			cmd = attrString(s.Attributes, AttrToolName)
		}
		info := CommandExecutionInfo{
			SpanID:    s.SpanID,
			TraceID:   s.TraceID,
			StepIndex: s.StepIndex,
			Command:   cmd,
			Args:      attrStringSlice(s.Attributes, AttrCommandArgs),
			Cwd:       attrString(s.Attributes, AttrCommandCwd),
		}
		if _, ok := s.Attributes[AttrCommandExitCode]; ok {
			info.ExitCode = attrInt(s.Attributes, AttrCommandExitCode)
			info.HasExit = true
		}
		infos = append(infos, info)
	}
	return infos
}

// BindExecRecordsToSpans enriches execute_tool spans with matching sandbox ExecRecord data
// matched by span_id (or trace_id + step_index fallback).
func BindExecRecordsToSpans(spans []types.Span, execs []types.ExecRecord) []types.Span {
	bySpan := make(map[string]types.ExecRecord, len(execs))
	byTraceStep := make(map[string]types.ExecRecord, len(execs))
	for _, ex := range execs {
		if ex.SpanID != "" {
			bySpan[ex.SpanID] = ex
		}
		if ex.TraceID != "" {
			key := fmt.Sprintf("%s:%d", ex.TraceID, ex.StepIndex)
			byTraceStep[key] = ex
		}
	}

	out := make([]types.Span, len(spans))
	copy(out, spans)
	for i := range out {
		s := &out[i]
		if s.OperationName != OpExecuteTool {
			continue
		}
		ex, ok := bySpan[s.SpanID]
		if !ok && s.TraceID != "" {
			key := fmt.Sprintf("%s:%d", s.TraceID, s.StepIndex)
			ex, ok = byTraceStep[key]
		}
		if !ok {
			continue
		}
		if s.Attributes == nil {
			s.Attributes = make(map[string]any)
		}
		s.Attributes[AttrToolType] = ToolTypeCommand
		s.Attributes[AttrCommandName] = ex.Command
		s.Attributes[AttrCommandArgs] = ex.Args
		s.Attributes[AttrCommandCwd] = ex.Cwd
		s.Attributes[AttrCommandExitCode] = ex.ExitCode
		if ex.Stdout != "" {
			s.Attributes[AttrCommandStdout] = truncate(ex.Stdout, 1024)
		}
		if ex.Stderr != "" {
			s.Attributes[AttrCommandStderr] = truncate(ex.Stderr, 1024)
		}
		if ex.ExitCode != 0 && s.StatusCode != "ERROR" {
			s.StatusCode = "ERROR"
			s.StatusMessage = fmt.Sprintf("command %s exited with %d", ex.Command, ex.ExitCode)
		}
	}
	return out
}

func attrString(attrs map[string]any, key string) string {
	if attrs == nil {
		return ""
	}
	v, ok := attrs[key]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func attrStringSlice(attrs map[string]any, key string) []string {
	if attrs == nil {
		return nil
	}
	raw, ok := attrs[key]
	if !ok || raw == nil {
		return nil
	}
	switch v := raw.(type) {
	case []string:
		return v
	case []any:
		res := make([]string, 0, len(v))
		for _, elem := range v {
			res = append(res, fmt.Sprint(elem))
		}
		return res
	case string:
		if strings.TrimSpace(v) == "" {
			return nil
		}
		return strings.Fields(v)
	}
	return nil
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "...(truncated)"
}
