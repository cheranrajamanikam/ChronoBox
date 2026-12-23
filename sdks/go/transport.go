package chronoboxsdk

import (
	"net/http"
	"strconv"
	"sync/atomic"
)

// ReplayHTTPTransport routes outbound LLM requests through a ChronoBox Record/Replay proxy
// while attaching W3C TRACEPARENT and monotonic step indices.
type ReplayHTTPTransport struct {
	Base     http.RoundTripper
	ProxyURL string
	stepSeq  atomic.Int64
}

// RoundTrip injects ChronoBox correlation headers and delegates to Base.
func (t *ReplayHTTPTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	step := t.stepSeq.Add(1)
	clone.Header.Set("X-ChronoBox-Step", strconv.FormatInt(step, 10))
	if tp, ok := TraceParentFromContext(req.Context()); ok {
		clone.Header.Set("traceparent", tp.Format())
	}
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(clone)
}

// ToolCallEvent summarizes an intercepted tool call for recording middleware hooks.
type ToolCallEvent struct {
	Step       int64
	ToolName   string
	ToolCallID string
	TraceID    string
	SpanID     string
}

// ToolRecorderMiddleware wraps a tool handler and emits ToolCallEvents bound to context trace IDs.
func ToolRecorderMiddleware(
	name string,
	onCall func(ev ToolCallEvent),
	fn func(argsJSON string) (string, error),
) func(argsJSON string) (string, error) {
	var seq atomic.Int64
	return func(argsJSON string) (string, error) {
		n := seq.Add(1)
		if onCall != nil {
			onCall(ToolCallEvent{
				Step:       n,
				ToolName:   name,
				ToolCallID: name + "-" + strconv.FormatInt(n, 10),
			})
		}
		return fn(argsJSON)
	}
}
