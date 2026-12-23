package otel

import (
	"time"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// ToolException captures a normalized gen_ai.execute_tool.exception (or exception) event.
type ToolException struct {
	TraceID    string    `json:"trace_id"`
	SpanID     string    `json:"span_id"`
	StepIndex  int       `json:"step_index"`
	ToolName   string    `json:"tool_name,omitempty"`
	ToolCallID string    `json:"tool_call_id,omitempty"`
	EventName  string    `json:"event_name"`
	Type       string    `json:"type"`
	Message    string    `json:"message"`
	Stacktrace string    `json:"stacktrace,omitempty"`
	Escaped    bool      `json:"escaped"`
	Timestamp  time.Time `json:"timestamp"`
}

// ExtractToolExceptions collects all tool exception events from spans.
func ExtractToolExceptions(spans []types.Span) []ToolException {
	var out []ToolException
	for _, s := range spans {
		toolName := attrString(s.Attributes, AttrToolName)
		toolCallID := attrString(s.Attributes, AttrToolCallID)
		for _, ev := range s.Events {
			if ev.Name != EventToolException && ev.Name != EventException {
				continue
			}
			exType := attrString(ev.Attributes, AttrExceptionType)
			if exType == "" {
				exType = attrString(ev.Attributes, AttrErrorType)
			}
			if exType == "" {
				exType = "ToolExecutionError"
			}
			msg := attrString(ev.Attributes, AttrExceptionMessage)
			if msg == "" {
				msg = s.StatusMessage
			}
			escaped := false
			if b, ok := ev.Attributes[AttrExceptionEscaped].(bool); ok {
				escaped = b
			}
			evTool := attrString(ev.Attributes, AttrToolName)
			if evTool == "" {
				evTool = toolName
			}
			out = append(out, ToolException{
				TraceID:    s.TraceID,
				SpanID:     s.SpanID,
				StepIndex:  s.StepIndex,
				ToolName:   evTool,
				ToolCallID: toolCallID,
				EventName:  ev.Name,
				Type:       exType,
				Message:    msg,
				Stacktrace: attrString(ev.Attributes, AttrExceptionStacktrace),
				Escaped:    escaped,
				Timestamp:  ev.Timestamp,
			})
		}
	}
	return out
}
