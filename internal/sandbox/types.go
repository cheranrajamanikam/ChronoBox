package sandbox

import (
	"context"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// RunSpec describes a single sandboxed command execution bound to an OTel execute_tool span.
type RunSpec struct {
	StepIndex   int
	Command     string
	Args        []string
	WorkDir     string
	Env         []string
	Timeout     time.Duration
	TraceParent otel.TraceParent
	Baggage     otel.Baggage
	OnStdout    func(chunk []byte)
	OnStderr    func(chunk []byte)
}

// ExecResult is the outcome returned by a SandboxRunner.
type ExecResult struct {
	Record      types.ExecRecord `json:"record"`
	PeakRSSMB   float64          `json:"peak_rss_mb"`
	TimedOut    bool             `json:"timed_out"`
	SignalSent  string           `json:"signal_sent,omitempty"`
}

// ExecLogEntry matches a single newline-delimited row in exec.jsonl.
type ExecLogEntry struct {
	StepIndex   int       `json:"step_index"`
	Timestamp   time.Time `json:"timestamp"`
	Command     string    `json:"command"`
	Args        []string  `json:"args,omitempty"`
	Cwd         string    `json:"cwd"`
	Stdout      string    `json:"stdout"`
	Stderr      string    `json:"stderr"`
	ExitCode    int       `json:"exit_code"`
	DurationMS  int64     `json:"duration_ms"`
	TraceID     string    `json:"trace_id"`
	SpanID      string    `json:"span_id"`
	TraceParent string    `json:"traceparent,omitempty"`
	OOMKilled   bool      `json:"oom_killed,omitempty"`
	RSSPeakMB   float64   `json:"rss_peak_mb,omitempty"`
}

// SandboxRunner defines the unified execution contract for local and Docker sandboxes.
type SandboxRunner interface {
	Name() string
	Run(ctx context.Context, spec RunSpec) (ExecResult, error)
}
