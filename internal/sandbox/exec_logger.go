package sandbox

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// ExecLogger atomically appends span-bound ExecLogEntry JSON lines to exec.jsonl.
type ExecLogger struct {
	mu   sync.Mutex
	path string
	file *os.File
}

// OpenExecLogger opens or creates an exec.jsonl file for atomic appending.
func OpenExecLogger(path string) (*ExecLogger, error) {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create exec log dir: %w", err)
		}
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open exec.jsonl: %w", err)
	}
	return &ExecLogger{path: path, file: f}, nil
}

// Append writes a single ExecRecord bound to its W3C trace/span IDs as one JSONL line.
func (l *ExecLogger) Append(rec types.ExecRecord) error {
	entry := ExecLogEntry{
		StepIndex:   rec.StepIndex,
		Timestamp:   rec.Timestamp.UTC(),
		Command:     rec.Command,
		Args:        rec.Args,
		Cwd:         rec.Cwd,
		Stdout:      rec.Stdout,
		Stderr:      rec.Stderr,
		ExitCode:    rec.ExitCode,
		DurationMS:  rec.DurationMS,
		TraceID:     rec.TraceID,
		SpanID:      rec.SpanID,
		TraceParent: rec.TraceParent,
		OOMKilled:   rec.OOMKilled,
		RSSPeakMB:   rec.RSSPeakMB,
	}
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now().UTC()
	}
	line, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	line = append(line, '\n')

	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return fmt.Errorf("exec logger is closed")
	}
	if _, err := l.file.Write(line); err != nil {
		return err
	}
	return nil
}

// Close flushes and closes the underlying file handle.
func (l *ExecLogger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return nil
	}
	err := l.file.Close()
	l.file = nil
	return err
}

// ReadExecLog parses every JSONL entry from path.
func ReadExecLog(path string) ([]ExecLogEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var out []ExecLogEntry
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 4<<20)
	for sc.Scan() {
		raw := sc.Bytes()
		if len(raw) == 0 {
			continue
		}
		var e ExecLogEntry
		if err := json.Unmarshal(raw, &e); err != nil {
			return out, fmt.Errorf("decode exec.jsonl row: %w", err)
		}
		out = append(out, e)
	}
	return out, sc.Err()
}
