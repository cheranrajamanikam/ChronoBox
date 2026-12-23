package sandbox

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

func TestWorkspaceWalkerGitignoreAndDiff(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("*.tmp\nbuild/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "app.py"), []byte("print('v1')\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "debug.tmp"), []byte("ignore me"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "build"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "build", "out.bin"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	entries, err := WalkWorkspace(root)
	if err != nil {
		t.Fatalf("WalkWorkspace: %v", err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Path, ".tmp") || strings.HasPrefix(e.Path, "build/") {
			t.Fatalf("ignored path leaked into walk: %s", e.Path)
		}
	}
	if len(entries) != 2 { // .gitignore + app.py
		t.Fatalf("expected 2 entries, got %d (%+v)", len(entries), entries)
	}

	diff := ComputeLineDiff(19, "config.yaml", "host: prod\nworkers: 4\nretries: 3\n", "host: prod\nworkers: 0\n")
	if diff.ChangeType != "modified" || diff.Additions != 1 || diff.Deletions != 2 {
		t.Fatalf("unexpected diff metrics: %+v", diff)
	}
	if !strings.Contains(diff.UnifiedText, "-workers: 4") || !strings.Contains(diff.UnifiedText, "+workers: 0") {
		t.Fatalf("unexpected unified diff:\n%s", diff.UnifiedText)
	}
}

func TestStreamCaptureANSIAndExecLogger(t *testing.T) {
	ansi := "\x1b[31mERROR\x1b[0m pytest failed\n"
	sc := NewStreamCapture(64, nil)
	_, _ = sc.Write([]byte(ansi))
	if sc.String() != ansi {
		t.Fatalf("ANSI codes not preserved: %q", sc.String())
	}

	logPath := filepath.Join(t.TempDir(), "exec.jsonl")
	logger, err := OpenExecLogger(logPath)
	if err != nil {
		t.Fatal(err)
	}
	rec := types.ExecRecord{
		StepIndex:   5,
		Timestamp:   time.Now().UTC(),
		Command:     "pytest",
		Args:        []string{"-q"},
		Stdout:      ansi,
		ExitCode:    1,
		TraceID:     "4bf92f3577b34da6a3ce929d0e0e4736",
		SpanID:      "00f067aa0ba902b7",
		TraceParent: "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01",
	}
	if err := logger.Append(rec); err != nil {
		_ = logger.Close()
		t.Fatal(err)
	}
	if err := logger.Close(); err != nil {
		t.Fatal(err)
	}

	rows, err := ReadExecLog(logPath)
	if err != nil || len(rows) != 1 || rows[0].Stdout != ansi || rows[0].SpanID != rec.SpanID {
		t.Fatalf("unexpected exec.jsonl rows: %+v err=%v", rows, err)
	}
}
