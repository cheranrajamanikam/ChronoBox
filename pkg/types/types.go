package types

import "time"

// ReplayPace controls how fast replay emits recorded events and SSE frames.
type ReplayPace string

const (
	PaceInstant   ReplayPace = "instant"
	PaceRealtime  ReplayPace = "realtime"
	PaceStepGated ReplayPace = "step-gated"
)

// BundleMeta stores high-level metadata for a .cbox flight-recorder bundle.
type BundleMeta struct {
	ID              string            `json:"id"`
	Title           string            `json:"title"`
	Description     string            `json:"description"`
	AgentName       string            `json:"agent_name"`
	Model           string            `json:"model"`
	Provider        string            `json:"provider"`
	FailureCategory string            `json:"failure_category"`
	Severity        string            `json:"severity"`
	StepCount       int               `json:"step_count"`
	CrashStep       int               `json:"crash_step"`
	PeakMemoryMB    float64           `json:"peak_memory_mb"`
	MemoryLimitMB   float64           `json:"memory_limit_mb"`
	TotalTokens     int               `json:"total_tokens"`
	InputTokens     int               `json:"input_tokens"`
	OutputTokens    int               `json:"output_tokens"`
	EstimatedCost   float64           `json:"estimated_cost_usd"`
	DurationMS      int64             `json:"duration_ms"`
	ExitStatus      string            `json:"exit_status"`
	GenesisHash     string            `json:"genesis_hash"`
	HeadHash        string            `json:"head_hash"`
	RecommendedFix  string            `json:"recommended_fix"`
	Tags            []string          `json:"tags,omitempty"`
	Labels          map[string]string `json:"labels,omitempty"`
	CreatedAt       time.Time         `json:"created_at"`
}

// Step represents one discrete step in an agent's recorded trajectory.
type Step struct {
	Index           int       `json:"index"`
	Timestamp       time.Time `json:"timestamp"`
	Operation       string    `json:"operation"`
	AgentName       string    `json:"agent_name"`
	Model           string    `json:"model"`
	PromptHash      string    `json:"prompt_hash"`
	SystemPrompt    string    `json:"system_prompt,omitempty"`
	InputSummary    string    `json:"input_summary"`
	OutputSummary   string    `json:"output_summary"`
	ToolName        string    `json:"tool_name,omitempty"`
	ToolCallID      string    `json:"tool_call_id,omitempty"`
	ToolArgsJSON    string    `json:"tool_args_json,omitempty"`
	ToolResultJSON  string    `json:"tool_result_json,omitempty"`
	ExitCode        int       `json:"exit_code"`
	Status          string    `json:"status"`
	ErrorMessage    string    `json:"error_message,omitempty"`
	InputTokens     int       `json:"input_tokens"`
	OutputTokens    int       `json:"output_tokens"`
	DurationMS      int64     `json:"duration_ms"`
	MemoryMB        float64   `json:"memory_mb"`
	CPUPercent      float64   `json:"cpu_percent"`
	OOMKilled       bool      `json:"oom_killed"`
	SpanHash        string    `json:"span_hash"`
	FSRoot          string    `json:"fs_root"`
	ExecHash        string    `json:"exec_hash"`
	PrevHash        string    `json:"prev_hash"`
	MerkleHash      string    `json:"merkle_hash"`
	TraceID         string    `json:"trace_id"`
	SpanID          string    `json:"span_id"`
	IsDivergence    bool      `json:"is_divergence,omitempty"`
	DivergenceNote  string    `json:"divergence_note,omitempty"`
	FinishReason    string    `json:"finish_reason,omitempty"`
	CostUSD         float64   `json:"cost_usd"`
}

// SpanEvent represents an OpenTelemetry event attached to a span.
type SpanEvent struct {
	Name       string            `json:"name"`
	Timestamp  time.Time         `json:"timestamp"`
	Attributes map[string]any    `json:"attributes,omitempty"`
}

// Span represents a normalized OpenTelemetry gen_ai.* span.
type Span struct {
	TraceID       string         `json:"trace_id"`
	SpanID        string         `json:"span_id"`
	ParentSpanID  string         `json:"parent_span_id,omitempty"`
	StepIndex     int            `json:"step_index"`
	Name          string         `json:"name"`
	OperationName string         `json:"operation_name"`
	Kind          string         `json:"kind"`
	StartTime     time.Time      `json:"start_time"`
	EndTime       time.Time      `json:"end_time"`
	DurationMS    float64        `json:"duration_ms"`
	StatusCode    string         `json:"status_code"`
	StatusMessage string         `json:"status_message,omitempty"`
	Attributes    map[string]any `json:"attributes,omitempty"`
	Events        []SpanEvent    `json:"events,omitempty"`
}

// ExecRecord represents a single sandboxed command execution (exec.jsonl row).
type ExecRecord struct {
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

// DiffLine represents a single line inside a unified diff hunk.
type DiffLine struct {
	Type    string `json:"type"` // "context" | "add" | "del"
	OldLine int    `json:"old_line,omitempty"`
	NewLine int    `json:"new_line,omitempty"`
	Content string `json:"content"`
}

// DiffHunk represents a contiguous hunk in a unified file diff.
type DiffHunk struct {
	OldStart int        `json:"old_start"`
	OldLines int        `json:"old_lines"`
	NewStart int        `json:"new_start"`
	NewLines int        `json:"new_lines"`
	Header   string     `json:"header"`
	Lines    []DiffLine `json:"lines"`
}

// FileDiff records a file change for a given step.
type FileDiff struct {
	StepIndex   int        `json:"step_index"`
	Path        string     `json:"path"`
	ChangeType  string     `json:"change_type"` // "added" | "modified" | "deleted"
	OldHash     string     `json:"old_hash,omitempty"`
	NewHash     string     `json:"new_hash,omitempty"`
	Additions   int        `json:"additions"`
	Deletions   int        `json:"deletions"`
	Hunks       []DiffHunk `json:"hunks,omitempty"`
	UnifiedText string     `json:"unified_text,omitempty"`
}

// FSEntry describes one file in a content-addressed filesystem snapshot.
type FSEntry struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	Mode   uint32 `json:"mode"`
	SHA256 string `json:"sha256"`
}

// FSManifest is the Merkle-rooted manifest of a workspace at a step.
type FSManifest struct {
	StepIndex int       `json:"step_index"`
	RootHash  string    `json:"root_hash"`
	Entries   []FSEntry `json:"entries"`
}

// TelemetrySample captures process / cgroup memory and CPU metrics at a step.
type TelemetrySample struct {
	StepIndex     int       `json:"step_index"`
	Timestamp     time.Time `json:"timestamp"`
	RSSMB         float64   `json:"rss_mb"`
	CgroupCurrent float64   `json:"cgroup_current_mb"`
	CgroupLimit   float64   `json:"cgroup_limit_mb"`
	CPUPercent    float64   `json:"cpu_percent"`
	OOMEvents     int       `json:"oom_events"`
	OOMKills      int       `json:"oom_kills"`
}

// SSEFrame stores one raw SSE frame with relative timing for bit-for-bit replay.
type SSEFrame struct {
	Seq     int    `json:"seq"`
	DeltaMS int64  `json:"delta_ms"`
	Event   string `json:"event,omitempty"`
	Data    string `json:"data"`
	Raw     string `json:"raw"`
}

// CassetteEntry stores a recorded LLM or MCP exchange for $0 deterministic replay.
type CassetteEntry struct {
	ID            string            `json:"id"`
	StepIndex     int               `json:"step_index"`
	Protocol      string            `json:"protocol"` // "openai" | "anthropic" | "gemini" | "mcp-stdio" | "mcp-http"
	Provider      string            `json:"provider"`
	Model         string            `json:"model,omitempty"`
	Endpoint      string            `json:"endpoint"`
	Method        string            `json:"method"`
	CanonicalHash string            `json:"canonical_hash"`
	ToolCallID    string            `json:"tool_call_id,omitempty"`
	RequestBody   string            `json:"request_body"`
	ResponseCode  int               `json:"response_code"`
	ResponseHdrs  map[string]string `json:"response_headers,omitempty"`
	ResponseBody  string            `json:"response_body"`
	IsStream      bool              `json:"is_stream"`
	SSEFrames     []SSEFrame        `json:"sse_frames,omitempty"`
	InputTokens   int               `json:"input_tokens"`
	OutputTokens  int               `json:"output_tokens"`
	LatencyMS     int64             `json:"latency_ms"`
	CostUSD       float64           `json:"cost_usd"`
	CreatedAt     time.Time         `json:"created_at"`
}

// TamperFinding details a single Merkle chain verification mismatch.
type TamperFinding struct {
	StepIndex  int    `json:"step_index"`
	Field      string `json:"field"`
	Expected   string `json:"expected"`
	Actual     string `json:"actual"`
	Message    string `json:"message"`
}

// VerifyReport is returned after validating a bundle's chained SHA-256 Merkle log.
type VerifyReport struct {
	BundleID      string          `json:"bundle_id"`
	Valid         bool            `json:"valid"`
	StepsChecked  int             `json:"steps_checked"`
	GenesisHash   string          `json:"genesis_hash"`
	HeadHash      string          `json:"head_hash"`
	FirstTampered int             `json:"first_tampered_step"`
	Findings      []TamperFinding `json:"findings,omitempty"`
	DurationMS    int64           `json:"duration_ms"`
	CheckedAt     time.Time       `json:"checked_at"`
}

// DivergenceSignal captures one of the 4 divergence checks at a step.
type DivergenceSignal struct {
	Kind      string `json:"kind"` // "prompt_hash" | "tool_args" | "exit_code" | "fs_merkle"
	StepIndex int    `json:"step_index"`
	Expected  string `json:"expected"`
	Actual    string `json:"actual"`
	Severity  string `json:"severity"` // "critical" | "warning" | "info"
	Detail    string `json:"detail"`
}

// DivergenceReport summarizes the 4-signal comparison between two trajectories.
type DivergenceReport struct {
	BundleID       string             `json:"bundle_id"`
	Diverged       bool               `json:"diverged"`
	FirstStep      int                `json:"first_diverging_step"`
	StepsCompared  int                `json:"steps_compared"`
	MatchedSteps   int                `json:"matched_steps"`
	Signals        []DivergenceSignal `json:"signals,omitempty"`
	Summary        string             `json:"summary"`
	GeneratedAt    time.Time          `json:"generated_at"`
}

// ForkPatch defines a counterfactual mutation injected at step K.
type ForkPatch struct {
	Type           string `json:"type"` // "prompt" | "file" | "tool_mock"
	SystemPrompt   string `json:"system_prompt,omitempty"`
	MessageAppend  string `json:"message_append,omitempty"`
	FilePath       string `json:"file_path,omitempty"`
	FileContent    string `json:"file_content,omitempty"`
	ToolName       string `json:"tool_name,omitempty"`
	ToolCallID     string `json:"tool_call_id,omitempty"`
	MockResultJSON string `json:"mock_result_json,omitempty"`
	Note           string `json:"note,omitempty"`
}

// ForkRequest starts a time-travel fork from step K with one or more patches.
type ForkRequest struct {
	BundleID string      `json:"bundle_id"`
	ForkStep int         `json:"fork_step"`
	Label    string      `json:"label,omitempty"`
	Patches  []ForkPatch `json:"patches"`
}

// StepComparison aligns an original step with its forked counterpart.
type StepComparison struct {
	StepIndex       int     `json:"step_index"`
	Status          string  `json:"status"` // "identical" | "patched" | "diverged" | "resolved" | "added" | "removed"
	OriginalSummary string  `json:"original_summary"`
	ForkedSummary   string  `json:"forked_summary"`
	OriginalExit    int     `json:"original_exit"`
	ForkedExit      int     `json:"forked_exit"`
	OriginalMemMB   float64 `json:"original_mem_mb"`
	ForkedMemMB     float64 `json:"forked_mem_mb"`
	OriginalTokens  int     `json:"original_tokens"`
	ForkedTokens    int     `json:"forked_tokens"`
	OriginalHash    string  `json:"original_hash"`
	ForkedHash      string  `json:"forked_hash"`
	DeltaNote       string  `json:"delta_note,omitempty"`
}

// CostDelta summarizes token and dollar savings from a fork or replay.
type CostDelta struct {
	OriginalTokens int     `json:"original_tokens"`
	ForkedTokens   int     `json:"forked_tokens"`
	TokensSaved    int     `json:"tokens_saved"`
	OriginalCost   float64 `json:"original_cost_usd"`
	ForkedCost     float64 `json:"forked_cost_usd"`
	ReplayCost     float64 `json:"replay_cost_usd"`
	CostSavedUSD   float64 `json:"cost_saved_usd"`
	SavingsPercent float64 `json:"savings_percent"`
}

// ForkResult captures the full output of a time-travel fork execution.
type ForkResult struct {
	ForkID        string           `json:"fork_id"`
	BundleID      string           `json:"bundle_id"`
	Label         string           `json:"label"`
	ForkStep      int              `json:"fork_step"`
	Outcome       string           `json:"outcome"` // "resolved" | "improved" | "failed"
	OutcomeNote   string           `json:"outcome_note"`
	Patches       []ForkPatch      `json:"patches"`
	ForkedSteps   []Step           `json:"forked_steps"`
	Comparisons   []StepComparison `json:"comparisons"`
	CostDelta     CostDelta        `json:"cost_delta"`
	OriginalHead  string           `json:"original_head_hash"`
	ForkedHead    string           `json:"forked_head_hash"`
	DiffSummary   string           `json:"diff_summary"`
	CreatedAt     time.Time        `json:"created_at"`
}

// ReplayResult summarizes a deterministic $0 replay run.
type ReplayResult struct {
	BundleID        string            `json:"bundle_id"`
	Success         bool              `json:"success"`
	StepsReplayed   int               `json:"steps_replayed"`
	TotalSteps      int               `json:"total_steps"`
	Pace            ReplayPace        `json:"pace"`
	CostSavedUSD    float64           `json:"cost_saved_usd"`
	ReplayCostUSD   float64           `json:"replay_cost_usd"`
	DurationMS      int64             `json:"duration_ms"`
	MerkleVerified  bool              `json:"merkle_verified"`
	Divergence      *DivergenceReport `json:"divergence,omitempty"`
	CompletedAt     time.Time         `json:"completed_at"`
}
