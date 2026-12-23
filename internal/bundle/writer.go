package bundle

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// Writer writes a deterministic, Merkle-chained .cbox SQLite bundle.
type Writer struct {
	mu      sync.Mutex
	db      *sql.DB
	path    string
	meta    types.BundleMeta
	prev    string
	closed  bool
}

// Create initializes a new .cbox SQLite bundle at path and stores initial metadata.
func Create(path string, meta types.BundleMeta) (*Writer, error) {
	db, err := OpenDB(path)
	if err != nil {
		return nil, err
	}
	if err := Migrate(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	if meta.CreatedAt.IsZero() {
		meta.CreatedAt = time.Now().UTC()
	}
	if meta.GenesisHash == "" {
		sum := sha256.Sum256([]byte("chronobox-genesis:" + meta.ID))
		meta.GenesisHash = hex.EncodeToString(sum[:])
	}
	w := &Writer{
		db:   db,
		path: path,
		meta: meta,
		prev: meta.GenesisHash,
	}
	if err := w.upsertMetaLocked(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return w, nil
}

// Path returns the filesystem path of the bundle database.
func (w *Writer) Path() string {
	return w.path
}

// DB exposes the underlying database handle for internal store helpers (e.g., BlobStore).
func (w *Writer) DB() *sql.DB {
	return w.db
}

// AppendStep transactionally persists a step with its spans, exec records, FS diffs,
// snapshot manifest, and telemetry sample, updating the chained Merkle step hash.
func (w *Writer) AppendStep(
	step types.Step,
	spans []types.Span,
	execs []types.ExecRecord,
	diffs []types.FileDiff,
	snapshot *types.FSManifest,
	telemetry *types.TelemetrySample,
) (types.Step, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return step, fmt.Errorf("bundle writer is closed")
	}

	if step.Timestamp.IsZero() {
		step.Timestamp = time.Now().UTC()
	}
	if step.SpanHash == "" {
		step.SpanHash = hashJSON(spans)
	}
	if step.ExecHash == "" {
		step.ExecHash = hashJSON(execs)
	}
	if snapshot != nil && snapshot.RootHash != "" && step.FSRoot == "" {
		step.FSRoot = snapshot.RootHash
	}
	if step.FSRoot == "" {
		step.FSRoot = emptySHA256()
	}
	step.PrevHash = w.prev
	step.MerkleHash = stepMerkleDigest(step.PrevHash, step.SpanHash, step.FSRoot, step.ExecHash)

	tx, err := w.db.Begin()
	if err != nil {
		return step, fmt.Errorf("begin step %d tx: %w", step.Index, err)
	}
	rollback := func(err error) (types.Step, error) {
		_ = tx.Rollback()
		return step, err
	}

	if _, err := tx.Exec(`
INSERT OR REPLACE INTO steps (
	step_index, timestamp, operation, agent_name, model, prompt_hash, system_prompt,
	input_summary, output_summary, tool_name, tool_call_id, tool_args_json, tool_result_json,
	exit_code, status, error_message, input_tokens, output_tokens, duration_ms,
	memory_mb, cpu_percent, oom_killed, span_hash, fs_root, exec_hash, prev_hash, merkle_hash,
	trace_id, span_id, is_divergence, divergence_note, finish_reason, cost_usd
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		step.Index, step.Timestamp.UTC().Format(time.RFC3339Nano), step.Operation, step.AgentName, step.Model,
		step.PromptHash, step.SystemPrompt, step.InputSummary, step.OutputSummary, step.ToolName,
		step.ToolCallID, step.ToolArgsJSON, step.ToolResultJSON, step.ExitCode, step.Status,
		step.ErrorMessage, step.InputTokens, step.OutputTokens, step.DurationMS, step.MemoryMB,
		step.CPUPercent, boolToInt(step.OOMKilled), step.SpanHash, step.FSRoot, step.ExecHash,
		step.PrevHash, step.MerkleHash, step.TraceID, step.SpanID, boolToInt(step.IsDivergence),
		step.DivergenceNote, step.FinishReason, step.CostUSD,
	); err != nil {
		return rollback(fmt.Errorf("insert step %d: %w", step.Index, err))
	}

	for _, sp := range spans {
		attrJSON, _ := json.Marshal(sp.Attributes)
		if _, err := tx.Exec(`
INSERT OR REPLACE INTO spans (
	trace_id, span_id, parent_span_id, step_index, name, operation_name, kind,
	start_time, end_time, duration_ms, status_code, status_message, attributes_json
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			sp.TraceID, sp.SpanID, sp.ParentSpanID, sp.StepIndex, sp.Name, sp.OperationName, sp.Kind,
			sp.StartTime.UTC().Format(time.RFC3339Nano), sp.EndTime.UTC().Format(time.RFC3339Nano),
			sp.DurationMS, sp.StatusCode, sp.StatusMessage, string(attrJSON),
		); err != nil {
			return rollback(fmt.Errorf("insert span %s: %w", sp.SpanID, err))
		}
		for _, ev := range sp.Events {
			evJSON, _ := json.Marshal(ev.Attributes)
			if _, err := tx.Exec(`
INSERT INTO span_events (trace_id, span_id, step_index, name, timestamp, attributes_json)
VALUES (?, ?, ?, ?, ?, ?)`,
				sp.TraceID, sp.SpanID, sp.StepIndex, ev.Name,
				ev.Timestamp.UTC().Format(time.RFC3339Nano), string(evJSON),
			); err != nil {
				return rollback(fmt.Errorf("insert span event %s: %w", ev.Name, err))
			}
		}
	}

	for _, ex := range execs {
		argsJSON, _ := json.Marshal(ex.Args)
		if _, err := tx.Exec(`
INSERT INTO exec_records (
	step_index, timestamp, command, args_json, cwd, stdout, stderr,
	exit_code, duration_ms, trace_id, span_id, traceparent, oom_killed, rss_peak_mb
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			ex.StepIndex, ex.Timestamp.UTC().Format(time.RFC3339Nano), ex.Command, string(argsJSON),
			ex.Cwd, ex.Stdout, ex.Stderr, ex.ExitCode, ex.DurationMS, ex.TraceID, ex.SpanID,
			ex.TraceParent, boolToInt(ex.OOMKilled), ex.RSSPeakMB,
		); err != nil {
			return rollback(fmt.Errorf("insert exec record: %w", err))
		}
	}

	for _, df := range diffs {
		hunksJSON, _ := json.Marshal(df.Hunks)
		if _, err := tx.Exec(`
INSERT INTO fs_diffs (
	step_index, path, change_type, old_hash, new_hash, additions, deletions, hunks_json, unified_text
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			df.StepIndex, df.Path, df.ChangeType, df.OldHash, df.NewHash,
			df.Additions, df.Deletions, string(hunksJSON), df.UnifiedText,
		); err != nil {
			return rollback(fmt.Errorf("insert fs diff %s: %w", df.Path, err))
		}
	}

	if snapshot != nil {
		entriesJSON, _ := json.Marshal(snapshot.Entries)
		if _, err := tx.Exec(`
INSERT OR REPLACE INTO fs_snapshots (step_index, root_hash, entries_json) VALUES (?, ?, ?)`,
			snapshot.StepIndex, snapshot.RootHash, string(entriesJSON),
		); err != nil {
			return rollback(fmt.Errorf("insert fs snapshot %d: %w", snapshot.StepIndex, err))
		}
	}

	if telemetry != nil {
		if _, err := tx.Exec(`
INSERT OR REPLACE INTO telemetry_samples (
	step_index, timestamp, rss_mb, cgroup_current_mb, cgroup_limit_mb, cpu_percent, oom_events, oom_kills
) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			telemetry.StepIndex, telemetry.Timestamp.UTC().Format(time.RFC3339Nano),
			telemetry.RSSMB, telemetry.CgroupCurrent, telemetry.CgroupLimit,
			telemetry.CPUPercent, telemetry.OOMEvents, telemetry.OOMKills,
		); err != nil {
			return rollback(fmt.Errorf("insert telemetry %d: %w", telemetry.StepIndex, err))
		}
	}

	if err := tx.Commit(); err != nil {
		return step, fmt.Errorf("commit step %d: %w", step.Index, err)
	}

	w.prev = step.MerkleHash
	w.meta.HeadHash = step.MerkleHash
	if step.Index > w.meta.StepCount {
		w.meta.StepCount = step.Index
	}
	w.meta.InputTokens += step.InputTokens
	w.meta.OutputTokens += step.OutputTokens
	w.meta.TotalTokens = w.meta.InputTokens + w.meta.OutputTokens
	w.meta.EstimatedCost += step.CostUSD
	w.meta.DurationMS += step.DurationMS
	if step.MemoryMB > w.meta.PeakMemoryMB {
		w.meta.PeakMemoryMB = step.MemoryMB
	}
	return step, nil
}

// PutCassette stores a recorded LLM or MCP exchange for deterministic $0 replay.
func (w *Writer) PutCassette(entry types.CassetteEntry) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return fmt.Errorf("bundle writer is closed")
	}
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now().UTC()
	}
	hdrsJSON, _ := json.Marshal(entry.ResponseHdrs)
	framesJSON, _ := json.Marshal(entry.SSEFrames)
	_, err := w.db.Exec(`
INSERT OR REPLACE INTO cassette_entries (
	id, step_index, protocol, provider, model, endpoint, method, canonical_hash, tool_call_id,
	request_body, response_code, response_headers_json, response_body, is_stream, sse_frames_json,
	input_tokens, output_tokens, latency_ms, cost_usd, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		entry.ID, entry.StepIndex, entry.Protocol, entry.Provider, entry.Model, entry.Endpoint,
		entry.Method, entry.CanonicalHash, entry.ToolCallID, entry.RequestBody, entry.ResponseCode,
		string(hdrsJSON), entry.ResponseBody, boolToInt(entry.IsStream), string(framesJSON),
		entry.InputTokens, entry.OutputTokens, entry.LatencyMS, entry.CostUSD,
		entry.CreatedAt.UTC().Format(time.RFC3339Nano),
	)
	return err
}

// PutBlob inserts a content-addressed blob directly into the bundle SQLite store.
func (w *Writer) PutBlob(content []byte) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return "", fmt.Errorf("bundle writer is closed")
	}
	sum := sha256.Sum256(content)
	h := hex.EncodeToString(sum[:])
	_, err := w.db.Exec(`INSERT OR IGNORE INTO blobs (sha256, size, content) VALUES (?, ?, ?)`, h, len(content), content)
	return h, err
}

// SaveFork persists a ForkResult inside the bundle.
func (w *Writer) SaveFork(res types.ForkResult) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return fmt.Errorf("bundle writer is closed")
	}
	if res.CreatedAt.IsZero() {
		res.CreatedAt = time.Now().UTC()
	}
	payload, err := json.Marshal(res)
	if err != nil {
		return err
	}
	_, err = w.db.Exec(`
INSERT OR REPLACE INTO forks (fork_id, bundle_id, label, fork_step, outcome, result_json, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
		res.ForkID, res.BundleID, res.Label, res.ForkStep, res.Outcome, string(payload),
		res.CreatedAt.UTC().Format(time.RFC3339Nano),
	)
	return err
}

// UpdateMeta persists the latest BundleMeta snapshot.
func (w *Writer) UpdateMeta(meta types.BundleMeta) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return fmt.Errorf("bundle writer is closed")
	}
	if meta.GenesisHash == "" {
		meta.GenesisHash = w.meta.GenesisHash
	}
	if meta.HeadHash == "" {
		meta.HeadHash = w.prev
	}
	w.meta = meta
	return w.upsertMetaLocked()
}

// Close flushes metadata and closes the underlying SQLite handle.
func (w *Writer) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return nil
	}
	_ = w.upsertMetaLocked()
	w.closed = true
	return w.db.Close()
}

func (w *Writer) upsertMetaLocked() error {
	tagsJSON, _ := json.Marshal(w.meta.Tags)
	labelsJSON, _ := json.Marshal(w.meta.Labels)
	_, err := w.db.Exec(`
INSERT OR REPLACE INTO bundle_meta (
	id, title, description, agent_name, model, provider, failure_category, severity,
	step_count, crash_step, peak_memory_mb, memory_limit_mb, total_tokens, input_tokens,
	output_tokens, estimated_cost_usd, duration_ms, exit_status, genesis_hash, head_hash,
	recommended_fix, tags_json, labels_json, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		w.meta.ID, w.meta.Title, w.meta.Description, w.meta.AgentName, w.meta.Model, w.meta.Provider,
		w.meta.FailureCategory, w.meta.Severity, w.meta.StepCount, w.meta.CrashStep,
		w.meta.PeakMemoryMB, w.meta.MemoryLimitMB, w.meta.TotalTokens, w.meta.InputTokens,
		w.meta.OutputTokens, w.meta.EstimatedCost, w.meta.DurationMS, w.meta.ExitStatus,
		w.meta.GenesisHash, w.meta.HeadHash, w.meta.RecommendedFix, string(tagsJSON),
		string(labelsJSON), w.meta.CreatedAt.UTC().Format(time.RFC3339Nano),
	)
	return err
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func emptySHA256() string {
	sum := sha256.Sum256(nil)
	return hex.EncodeToString(sum[:])
}

func hashJSON(v any) string {
	data, _ := json.Marshal(v)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func stepMerkleDigest(prevHash, spanHash, fsRoot, execHash string) string {
	h := sha256.New()
	_, _ = h.Write([]byte(prevHash))
	_, _ = h.Write([]byte("|"))
	_, _ = h.Write([]byte(spanHash))
	_, _ = h.Write([]byte("|"))
	_, _ = h.Write([]byte(fsRoot))
	_, _ = h.Write([]byte("|"))
	_, _ = h.Write([]byte(execHash))
	return hex.EncodeToString(h.Sum(nil))
}
