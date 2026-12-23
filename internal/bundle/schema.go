package bundle

import (
	"database/sql"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"
)

type migration struct {
	version int
	name    string
	sql     string
}

var migrations = []migration{
	{
		version: 1,
		name:    "init_cbox_schema",
		sql: `
CREATE TABLE IF NOT EXISTS bundle_meta (
	id TEXT PRIMARY KEY,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	agent_name TEXT NOT NULL DEFAULT '',
	model TEXT NOT NULL DEFAULT '',
	provider TEXT NOT NULL DEFAULT '',
	failure_category TEXT NOT NULL DEFAULT '',
	severity TEXT NOT NULL DEFAULT 'medium',
	step_count INTEGER NOT NULL DEFAULT 0,
	crash_step INTEGER NOT NULL DEFAULT 0,
	peak_memory_mb REAL NOT NULL DEFAULT 0,
	memory_limit_mb REAL NOT NULL DEFAULT 0,
	total_tokens INTEGER NOT NULL DEFAULT 0,
	input_tokens INTEGER NOT NULL DEFAULT 0,
	output_tokens INTEGER NOT NULL DEFAULT 0,
	estimated_cost_usd REAL NOT NULL DEFAULT 0,
	duration_ms INTEGER NOT NULL DEFAULT 0,
	exit_status TEXT NOT NULL DEFAULT '',
	genesis_hash TEXT NOT NULL DEFAULT '',
	head_hash TEXT NOT NULL DEFAULT '',
	recommended_fix TEXT NOT NULL DEFAULT '',
	tags_json TEXT NOT NULL DEFAULT '[]',
	labels_json TEXT NOT NULL DEFAULT '{}',
	created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS steps (
	step_index INTEGER PRIMARY KEY,
	timestamp TEXT NOT NULL,
	operation TEXT NOT NULL,
	agent_name TEXT NOT NULL DEFAULT '',
	model TEXT NOT NULL DEFAULT '',
	prompt_hash TEXT NOT NULL DEFAULT '',
	system_prompt TEXT NOT NULL DEFAULT '',
	input_summary TEXT NOT NULL DEFAULT '',
	output_summary TEXT NOT NULL DEFAULT '',
	tool_name TEXT NOT NULL DEFAULT '',
	tool_call_id TEXT NOT NULL DEFAULT '',
	tool_args_json TEXT NOT NULL DEFAULT '',
	tool_result_json TEXT NOT NULL DEFAULT '',
	exit_code INTEGER NOT NULL DEFAULT 0,
	status TEXT NOT NULL DEFAULT 'ok',
	error_message TEXT NOT NULL DEFAULT '',
	input_tokens INTEGER NOT NULL DEFAULT 0,
	output_tokens INTEGER NOT NULL DEFAULT 0,
	duration_ms INTEGER NOT NULL DEFAULT 0,
	memory_mb REAL NOT NULL DEFAULT 0,
	cpu_percent REAL NOT NULL DEFAULT 0,
	oom_killed INTEGER NOT NULL DEFAULT 0,
	span_hash TEXT NOT NULL,
	fs_root TEXT NOT NULL,
	exec_hash TEXT NOT NULL,
	prev_hash TEXT NOT NULL,
	merkle_hash TEXT NOT NULL,
	trace_id TEXT NOT NULL DEFAULT '',
	span_id TEXT NOT NULL DEFAULT '',
	is_divergence INTEGER NOT NULL DEFAULT 0,
	divergence_note TEXT NOT NULL DEFAULT '',
	finish_reason TEXT NOT NULL DEFAULT '',
	cost_usd REAL NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS spans (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	trace_id TEXT NOT NULL,
	span_id TEXT NOT NULL,
	parent_span_id TEXT NOT NULL DEFAULT '',
	step_index INTEGER NOT NULL,
	name TEXT NOT NULL,
	operation_name TEXT NOT NULL DEFAULT '',
	kind TEXT NOT NULL DEFAULT 'INTERNAL',
	start_time TEXT NOT NULL,
	end_time TEXT NOT NULL,
	duration_ms REAL NOT NULL DEFAULT 0,
	status_code TEXT NOT NULL DEFAULT 'UNSET',
	status_message TEXT NOT NULL DEFAULT '',
	attributes_json TEXT NOT NULL DEFAULT '{}',
	UNIQUE(trace_id, span_id)
);
CREATE INDEX IF NOT EXISTS idx_spans_step ON spans(step_index);
CREATE INDEX IF NOT EXISTS idx_spans_op ON spans(operation_name);

CREATE TABLE IF NOT EXISTS span_events (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	trace_id TEXT NOT NULL,
	span_id TEXT NOT NULL,
	step_index INTEGER NOT NULL,
	name TEXT NOT NULL,
	timestamp TEXT NOT NULL,
	attributes_json TEXT NOT NULL DEFAULT '{}'
);
CREATE INDEX IF NOT EXISTS idx_span_events_span ON span_events(trace_id, span_id);

CREATE TABLE IF NOT EXISTS exec_records (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	step_index INTEGER NOT NULL,
	timestamp TEXT NOT NULL,
	command TEXT NOT NULL,
	args_json TEXT NOT NULL DEFAULT '[]',
	cwd TEXT NOT NULL DEFAULT '',
	stdout TEXT NOT NULL DEFAULT '',
	stderr TEXT NOT NULL DEFAULT '',
	exit_code INTEGER NOT NULL DEFAULT 0,
	duration_ms INTEGER NOT NULL DEFAULT 0,
	trace_id TEXT NOT NULL DEFAULT '',
	span_id TEXT NOT NULL DEFAULT '',
	traceparent TEXT NOT NULL DEFAULT '',
	oom_killed INTEGER NOT NULL DEFAULT 0,
	rss_peak_mb REAL NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_exec_step ON exec_records(step_index);

CREATE TABLE IF NOT EXISTS fs_diffs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	step_index INTEGER NOT NULL,
	path TEXT NOT NULL,
	change_type TEXT NOT NULL,
	old_hash TEXT NOT NULL DEFAULT '',
	new_hash TEXT NOT NULL DEFAULT '',
	additions INTEGER NOT NULL DEFAULT 0,
	deletions INTEGER NOT NULL DEFAULT 0,
	hunks_json TEXT NOT NULL DEFAULT '[]',
	unified_text TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_fs_diffs_step ON fs_diffs(step_index);

CREATE TABLE IF NOT EXISTS fs_snapshots (
	step_index INTEGER PRIMARY KEY,
	root_hash TEXT NOT NULL,
	entries_json TEXT NOT NULL DEFAULT '[]'
);

CREATE TABLE IF NOT EXISTS blobs (
	sha256 TEXT PRIMARY KEY,
	size INTEGER NOT NULL,
	content BLOB NOT NULL
);

CREATE TABLE IF NOT EXISTS cassette_entries (
	id TEXT PRIMARY KEY,
	step_index INTEGER NOT NULL,
	protocol TEXT NOT NULL,
	provider TEXT NOT NULL DEFAULT '',
	model TEXT NOT NULL DEFAULT '',
	endpoint TEXT NOT NULL DEFAULT '',
	method TEXT NOT NULL DEFAULT 'POST',
	canonical_hash TEXT NOT NULL,
	tool_call_id TEXT NOT NULL DEFAULT '',
	request_body TEXT NOT NULL DEFAULT '',
	response_code INTEGER NOT NULL DEFAULT 200,
	response_headers_json TEXT NOT NULL DEFAULT '{}',
	response_body TEXT NOT NULL DEFAULT '',
	is_stream INTEGER NOT NULL DEFAULT 0,
	sse_frames_json TEXT NOT NULL DEFAULT '[]',
	input_tokens INTEGER NOT NULL DEFAULT 0,
	output_tokens INTEGER NOT NULL DEFAULT 0,
	latency_ms INTEGER NOT NULL DEFAULT 0,
	cost_usd REAL NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_cassette_lookup ON cassette_entries(step_index, canonical_hash, tool_call_id);

CREATE TABLE IF NOT EXISTS telemetry_samples (
	step_index INTEGER PRIMARY KEY,
	timestamp TEXT NOT NULL,
	rss_mb REAL NOT NULL DEFAULT 0,
	cgroup_current_mb REAL NOT NULL DEFAULT 0,
	cgroup_limit_mb REAL NOT NULL DEFAULT 0,
	cpu_percent REAL NOT NULL DEFAULT 0,
	oom_events INTEGER NOT NULL DEFAULT 0,
	oom_kills INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS forks (
	fork_id TEXT PRIMARY KEY,
	bundle_id TEXT NOT NULL,
	label TEXT NOT NULL DEFAULT '',
	fork_step INTEGER NOT NULL,
	outcome TEXT NOT NULL,
	result_json TEXT NOT NULL,
	created_at TEXT NOT NULL
);
`,
	},
}

// OpenDB opens a pure-Go SQLite .cbox database with portable single-file pragmas.
func OpenDB(path string) (*sql.DB, error) {
	dsn := path
	if !strings.Contains(path, "?") && path != ":memory:" {
		dsn = path + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %s: %w", path, err)
	}
	// Single-connection pool guarantees consistent transactions and clean Windows file release.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	pragmas := []string{
		"PRAGMA foreign_keys = ON;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA journal_mode = DELETE;",
		"PRAGMA synchronous = NORMAL;",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("exec pragma %q: %w", p, err)
		}
	}
	return db, nil
}

// Migrate applies all pending schema migrations in version order.
func Migrate(db *sql.DB) error {
	if _, err := db.Exec(`
CREATE TABLE IF NOT EXISTS schema_migrations (
	version INTEGER PRIMARY KEY,
	name TEXT NOT NULL,
	applied_at TEXT NOT NULL DEFAULT (datetime('now'))
);`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	for _, m := range migrations {
		var exists int
		err := db.QueryRow(`SELECT COUNT(1) FROM schema_migrations WHERE version = ?`, m.version).Scan(&exists)
		if err != nil {
			return fmt.Errorf("check migration %d: %w", m.version, err)
		}
		if exists > 0 {
			continue
		}
		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("begin migration %d: %w", m.version, err)
		}
		if _, err := tx.Exec(m.sql); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("apply migration %d (%s): %w", m.version, m.name, err)
		}
		if _, err := tx.Exec(`INSERT INTO schema_migrations (version, name) VALUES (?, ?)`, m.version, m.name); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("record migration %d: %w", m.version, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %d: %w", m.version, err)
		}
	}
	return nil
}
