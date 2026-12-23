package bundle

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"time"
)

// ArrowColumn describes one typed column compatible with Arrow/Parquet/DuckDB ingestion.
type ArrowColumn struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Nullable bool   `json:"nullable"`
}

// ArrowSchema returns the canonical Parquet/Arrow-compatible schema for step flight records.
func ArrowSchema() []ArrowColumn {
	return []ArrowColumn{
		{Name: "bundle_id", Type: "utf8", Nullable: false},
		{Name: "step_index", Type: "int32", Nullable: false},
		{Name: "timestamp", Type: "timestamp[ns, tz=UTC]", Nullable: false},
		{Name: "operation", Type: "utf8", Nullable: false},
		{Name: "agent_name", Type: "utf8", Nullable: true},
		{Name: "model", Type: "utf8", Nullable: true},
		{Name: "tool_name", Type: "utf8", Nullable: true},
		{Name: "status", Type: "utf8", Nullable: false},
		{Name: "exit_code", Type: "int32", Nullable: false},
		{Name: "input_tokens", Type: "int32", Nullable: false},
		{Name: "output_tokens", Type: "int32", Nullable: false},
		{Name: "duration_ms", Type: "int64", Nullable: false},
		{Name: "memory_mb", Type: "float64", Nullable: false},
		{Name: "cpu_percent", Type: "float64", Nullable: false},
		{Name: "oom_killed", Type: "bool", Nullable: false},
		{Name: "cost_usd", Type: "float64", Nullable: false},
		{Name: "prompt_hash", Type: "utf8", Nullable: false},
		{Name: "span_hash", Type: "utf8", Nullable: false},
		{Name: "fs_root", Type: "utf8", Nullable: false},
		{Name: "exec_hash", Type: "utf8", Nullable: false},
		{Name: "prev_hash", Type: "utf8", Nullable: false},
		{Name: "merkle_hash", Type: "utf8", Nullable: false},
		{Name: "trace_id", Type: "utf8", Nullable: false},
		{Name: "span_id", Type: "utf8", Nullable: false},
	}
}

// ExportTabularCSV emits a strict header-typed CSV ready for Parquet/Arrow/DuckDB conversion.
func ExportTabularCSV(r *Reader, w io.Writer) error {
	meta, err := r.Meta()
	if err != nil {
		return err
	}
	steps, err := r.Steps(0, 0)
	if err != nil {
		return err
	}

	cw := csv.NewWriter(w)
	schema := ArrowSchema()
	header := make([]string, len(schema))
	for i, col := range schema {
		header[i] = col.Name
	}
	if err := cw.Write(header); err != nil {
		return fmt.Errorf("write header: %w", err)
	}

	for _, s := range steps {
		row := []string{
			meta.ID,
			strconv.Itoa(s.Index),
			s.Timestamp.UTC().Format(time.RFC3339Nano),
			s.Operation,
			s.AgentName,
			s.Model,
			s.ToolName,
			s.Status,
			strconv.Itoa(s.ExitCode),
			strconv.Itoa(s.InputTokens),
			strconv.Itoa(s.OutputTokens),
			strconv.FormatInt(s.DurationMS, 10),
			strconv.FormatFloat(s.MemoryMB, 'f', 2, 64),
			strconv.FormatFloat(s.CPUPercent, 'f', 2, 64),
			strconv.FormatBool(s.OOMKilled),
			strconv.FormatFloat(s.CostUSD, 'f', 6, 64),
			s.PromptHash,
			s.SpanHash,
			s.FSRoot,
			s.ExecHash,
			s.PrevHash,
			s.MerkleHash,
			s.TraceID,
			s.SpanID,
		}
		if err := cw.Write(row); err != nil {
			return fmt.Errorf("write row step %d: %w", s.Index, err)
		}
	}
	cw.Flush()
	return cw.Error()
}
