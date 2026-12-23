package bundle

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// SpanFilter narrows Queries on spans inside a .cbox bundle.
type SpanFilter struct {
	StepIndex     int
	HasStepIndex  bool
	OperationName string
	StatusCode    string
	ToolName      string
}

// Reader provides concurrency-safe read access to a .cbox SQLite bundle.
type Reader struct {
	mu     sync.RWMutex
	db     *sql.DB
	path   string
	closed bool
}

// Open opens an existing .cbox SQLite bundle for reading.
func Open(path string) (*Reader, error) {
	db, err := OpenDB(path)
	if err != nil {
		return nil, err
	}
	return &Reader{db: db, path: path}, nil
}

// Path returns the path of the opened bundle.
func (r *Reader) Path() string {
	return r.path
}

// DB exposes the underlying SQLite connection for advanced auditing/tests.
func (r *Reader) DB() *sql.DB {
	return r.db
}

// Close closes the underlying SQLite database handle.
func (r *Reader) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil
	}
	r.closed = true
	return r.db.Close()
}

// Meta returns the BundleMeta record.
func (r *Reader) Meta() (types.BundleMeta, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var (
		m          types.BundleMeta
		tagsJSON   string
		labelsJSON string
		createdStr string
	)
	err := r.db.QueryRow(`
SELECT id, title, description, agent_name, model, provider, failure_category, severity,
       step_count, crash_step, peak_memory_mb, memory_limit_mb, total_tokens, input_tokens,
       output_tokens, estimated_cost_usd, duration_ms, exit_status, genesis_hash, head_hash,
       recommended_fix, tags_json, labels_json, created_at
FROM bundle_meta LIMIT 1`).Scan(
		&m.ID, &m.Title, &m.Description, &m.AgentName, &m.Model, &m.Provider, &m.FailureCategory,
		&m.Severity, &m.StepCount, &m.CrashStep, &m.PeakMemoryMB, &m.MemoryLimitMB, &m.TotalTokens,
		&m.InputTokens, &m.OutputTokens, &m.EstimatedCost, &m.DurationMS, &m.ExitStatus,
		&m.GenesisHash, &m.HeadHash, &m.RecommendedFix, &tagsJSON, &labelsJSON, &createdStr,
	)
	if err != nil {
		return m, fmt.Errorf("read bundle_meta: %w", err)
	}
	_ = json.Unmarshal([]byte(tagsJSON), &m.Tags)
	_ = json.Unmarshal([]byte(labelsJSON), &m.Labels)
	m.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdStr)
	return m, nil
}

// Steps returns steps in inclusive range [from, to]. If both <= 0, returns all steps.
func (r *Reader) Steps(from, to int) ([]types.Step, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	query := `
SELECT step_index, timestamp, operation, agent_name, model, prompt_hash, system_prompt,
       input_summary, output_summary, tool_name, tool_call_id, tool_args_json, tool_result_json,
       exit_code, status, error_message, input_tokens, output_tokens, duration_ms,
       memory_mb, cpu_percent, oom_killed, span_hash, fs_root, exec_hash, prev_hash, merkle_hash,
       trace_id, span_id, is_divergence, divergence_note, finish_reason, cost_usd
FROM steps`
	var args []any
	if from > 0 || to > 0 {
		var conds []string
		if from > 0 {
			conds = append(conds, "step_index >= ?")
			args = append(args, from)
		}
		if to > 0 {
			conds = append(conds, "step_index <= ?")
			args = append(args, to)
		}
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	query += " ORDER BY step_index ASC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query steps: %w", err)
	}
	defer rows.Close()

	var out []types.Step
	for rows.Next() {
		var (
			s      types.Step
			tsStr  string
			oomInt int
			divInt int
		)
		if err := rows.Scan(
			&s.Index, &tsStr, &s.Operation, &s.AgentName, &s.Model, &s.PromptHash, &s.SystemPrompt,
			&s.InputSummary, &s.OutputSummary, &s.ToolName, &s.ToolCallID, &s.ToolArgsJSON, &s.ToolResultJSON,
			&s.ExitCode, &s.Status, &s.ErrorMessage, &s.InputTokens, &s.OutputTokens, &s.DurationMS,
			&s.MemoryMB, &s.CPUPercent, &oomInt, &s.SpanHash, &s.FSRoot, &s.ExecHash, &s.PrevHash, &s.MerkleHash,
			&s.TraceID, &s.SpanID, &divInt, &s.DivergenceNote, &s.FinishReason, &s.CostUSD,
		); err != nil {
			return nil, fmt.Errorf("scan step: %w", err)
		}
		s.Timestamp, _ = time.Parse(time.RFC3339Nano, tsStr)
		s.OOMKilled = oomInt != 0
		s.IsDivergence = divInt != 0
		out = append(out, s)
	}
	return out, rows.Err()
}

// Step returns a single step by index.
func (r *Reader) Step(idx int) (types.Step, error) {
	list, err := r.Steps(idx, idx)
	if err != nil {
		return types.Step{}, err
	}
	if len(list) == 0 {
		return types.Step{}, fmt.Errorf("step %d not found", idx)
	}
	return list[0], nil
}

// Spans returns normalized spans matching filter, hydrated with events.
func (r *Reader) Spans(filter SpanFilter) ([]types.Span, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	query := `
SELECT trace_id, span_id, parent_span_id, step_index, name, operation_name, kind,
       start_time, end_time, duration_ms, status_code, status_message, attributes_json
FROM spans`
	var conds []string
	var args []any
	if filter.HasStepIndex {
		conds = append(conds, "step_index = ?")
		args = append(args, filter.StepIndex)
	}
	if filter.OperationName != "" {
		conds = append(conds, "operation_name = ?")
		args = append(args, filter.OperationName)
	}
	if filter.StatusCode != "" {
		conds = append(conds, "status_code = ?")
		args = append(args, filter.StatusCode)
	}
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	query += " ORDER BY step_index ASC, start_time ASC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query spans: %w", err)
	}
	defer rows.Close()

	var spans []types.Span
	for rows.Next() {
		var (
			sp       types.Span
			startStr string
			endStr   string
			attrJSON string
		)
		if err := rows.Scan(
			&sp.TraceID, &sp.SpanID, &sp.ParentSpanID, &sp.StepIndex, &sp.Name, &sp.OperationName,
			&sp.Kind, &startStr, &endStr, &sp.DurationMS, &sp.StatusCode, &sp.StatusMessage, &attrJSON,
		); err != nil {
			return nil, fmt.Errorf("scan span: %w", err)
		}
		sp.StartTime, _ = time.Parse(time.RFC3339Nano, startStr)
		sp.EndTime, _ = time.Parse(time.RFC3339Nano, endStr)
		_ = json.Unmarshal([]byte(attrJSON), &sp.Attributes)
		if filter.ToolName != "" {
			if tn, _ := sp.Attributes["gen_ai.tool.name"].(string); tn != filter.ToolName {
				continue
			}
		}
		spans = append(spans, sp)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Hydrate events for returned spans.
	for i := range spans {
		evRows, err := r.db.Query(`
SELECT name, timestamp, attributes_json FROM span_events WHERE trace_id = ? AND span_id = ? ORDER BY id ASC`,
			spans[i].TraceID, spans[i].SpanID)
		if err != nil {
			return nil, err
		}
		for evRows.Next() {
			var (
				ev     types.SpanEvent
				tsStr  string
				evJSON string
			)
			if err := evRows.Scan(&ev.Name, &tsStr, &evJSON); err != nil {
				_ = evRows.Close()
				return nil, err
			}
			ev.Timestamp, _ = time.Parse(time.RFC3339Nano, tsStr)
			_ = json.Unmarshal([]byte(evJSON), &ev.Attributes)
			spans[i].Events = append(spans[i].Events, ev)
		}
		_ = evRows.Close()
	}
	return spans, nil
}

// ExecRecords returns command executions for a step, or all if stepIdx <= 0.
func (r *Reader) ExecRecords(stepIdx int) ([]types.ExecRecord, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	query := `
SELECT step_index, timestamp, command, args_json, cwd, stdout, stderr,
       exit_code, duration_ms, trace_id, span_id, traceparent, oom_killed, rss_peak_mb
FROM exec_records`
	var args []any
	if stepIdx > 0 {
		query += " WHERE step_index = ?"
		args = append(args, stepIdx)
	}
	query += " ORDER BY step_index ASC, id ASC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []types.ExecRecord
	for rows.Next() {
		var (
			ex       types.ExecRecord
			tsStr    string
			argsJSON string
			oomInt   int
		)
		if err := rows.Scan(
			&ex.StepIndex, &tsStr, &ex.Command, &argsJSON, &ex.Cwd, &ex.Stdout, &ex.Stderr,
			&ex.ExitCode, &ex.DurationMS, &ex.TraceID, &ex.SpanID, &ex.TraceParent, &oomInt, &ex.RSSPeakMB,
		); err != nil {
			return nil, err
		}
		ex.Timestamp, _ = time.Parse(time.RFC3339Nano, tsStr)
		_ = json.Unmarshal([]byte(argsJSON), &ex.Args)
		ex.OOMKilled = oomInt != 0
		out = append(out, ex)
	}
	return out, rows.Err()
}

// FileDiffs returns filesystem diffs for a step, or all if stepIdx <= 0.
func (r *Reader) FileDiffs(stepIdx int) ([]types.FileDiff, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	query := `
SELECT step_index, path, change_type, old_hash, new_hash, additions, deletions, hunks_json, unified_text
FROM fs_diffs`
	var args []any
	if stepIdx > 0 {
		query += " WHERE step_index = ?"
		args = append(args, stepIdx)
	}
	query += " ORDER BY step_index ASC, path ASC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []types.FileDiff
	for rows.Next() {
		var (
			df        types.FileDiff
			hunksJSON string
		)
		if err := rows.Scan(
			&df.StepIndex, &df.Path, &df.ChangeType, &df.OldHash, &df.NewHash,
			&df.Additions, &df.Deletions, &hunksJSON, &df.UnifiedText,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(hunksJSON), &df.Hunks)
		out = append(out, df)
	}
	return out, rows.Err()
}

// Snapshot returns the filesystem manifest at stepIdx.
func (r *Reader) Snapshot(stepIdx int) (types.FSManifest, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var (
		m           types.FSManifest
		entriesJSON string
	)
	err := r.db.QueryRow(`SELECT step_index, root_hash, entries_json FROM fs_snapshots WHERE step_index = ?`, stepIdx).
		Scan(&m.StepIndex, &m.RootHash, &entriesJSON)
	if err != nil {
		return m, fmt.Errorf("snapshot for step %d: %w", stepIdx, err)
	}
	_ = json.Unmarshal([]byte(entriesJSON), &m.Entries)
	return m, nil
}

// GetBlob retrieves raw bytes for a content-addressed SHA-256 hash.
func (r *Reader) GetBlob(sha string) ([]byte, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var data []byte
	err := r.db.QueryRow(`SELECT content FROM blobs WHERE sha256 = ?`, sha).Scan(&data)
	if err != nil {
		return nil, fmt.Errorf("blob %s: %w", sha, err)
	}
	return data, nil
}

// Telemetry returns all recorded process/cgroup telemetry samples ordered by step.
func (r *Reader) Telemetry() ([]types.TelemetrySample, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rows, err := r.db.Query(`
SELECT step_index, timestamp, rss_mb, cgroup_current_mb, cgroup_limit_mb, cpu_percent, oom_events, oom_kills
FROM telemetry_samples ORDER BY step_index ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []types.TelemetrySample
	for rows.Next() {
		var (
			t     types.TelemetrySample
			tsStr string
		)
		if err := rows.Scan(&t.StepIndex, &tsStr, &t.RSSMB, &t.CgroupCurrent, &t.CgroupLimit,
			&t.CPUPercent, &t.OOMEvents, &t.OOMKills); err != nil {
			return nil, err
		}
		t.Timestamp, _ = time.Parse(time.RFC3339Nano, tsStr)
		out = append(out, t)
	}
	return out, rows.Err()
}

// Cassettes returns all recorded LLM/MCP cassette entries ordered by step.
func (r *Reader) Cassettes() ([]types.CassetteEntry, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rows, err := r.db.Query(`
SELECT id, step_index, protocol, provider, model, endpoint, method, canonical_hash, tool_call_id,
       request_body, response_code, response_headers_json, response_body, is_stream, sse_frames_json,
       input_tokens, output_tokens, latency_ms, cost_usd, created_at
FROM cassette_entries ORDER BY step_index ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []types.CassetteEntry
	for rows.Next() {
		var (
			c          types.CassetteEntry
			hdrsJSON   string
			framesJSON string
			streamInt  int
			tsStr      string
		)
		if err := rows.Scan(
			&c.ID, &c.StepIndex, &c.Protocol, &c.Provider, &c.Model, &c.Endpoint, &c.Method,
			&c.CanonicalHash, &c.ToolCallID, &c.RequestBody, &c.ResponseCode, &hdrsJSON,
			&c.ResponseBody, &streamInt, &framesJSON, &c.InputTokens, &c.OutputTokens,
			&c.LatencyMS, &c.CostUSD, &tsStr,
		); err != nil {
			return nil, err
		}
		c.IsStream = streamInt != 0
		_ = json.Unmarshal([]byte(hdrsJSON), &c.ResponseHdrs)
		_ = json.Unmarshal([]byte(framesJSON), &c.SSEFrames)
		c.CreatedAt, _ = time.Parse(time.RFC3339Nano, tsStr)
		out = append(out, c)
	}
	return out, rows.Err()
}

// Forks returns all saved ForkResult records inside the bundle.
func (r *Reader) Forks() ([]types.ForkResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rows, err := r.db.Query(`SELECT result_json FROM forks ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []types.ForkResult
	for rows.Next() {
		var payload string
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		var fr types.ForkResult
		if err := json.Unmarshal([]byte(payload), &fr); err == nil {
			out = append(out, fr)
		}
	}
	return out, rows.Err()
}
