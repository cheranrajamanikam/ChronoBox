package sandbox

import (
	"context"
	"runtime"
	"strings"
	"testing"

	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
)

func TestLocalRunnerAndTraceParentBinding(t *testing.T) {
	workDir := t.TempDir()
	runner := NewLocalRunner(workDir)

	tp, err := otel.NewTraceParent()
	if err != nil {
		t.Fatal(err)
	}
	cmdName, args := "sh", []string{"-c", "echo $TRACEPARENT"}
	if runtime.GOOS == "windows" {
		cmdName, args = "cmd", []string{"/c", "echo %TRACEPARENT%"}
	}

	var streamed strings.Builder
	res, err := runner.Run(context.Background(), RunSpec{
		StepIndex:   7,
		Command:     cmdName,
		Args:        args,
		WorkDir:     workDir,
		TraceParent: tp,
		Baggage:     otel.Baggage{"chronobox.test": "true"},
		OnStdout:    func(chunk []byte) { streamed.Write(chunk) },
	})
	if err != nil {
		t.Fatalf("runner.Run: %v", err)
	}
	if res.Record.ExitCode != 0 {
		t.Fatalf("expected exit 0, got %d (stderr=%s)", res.Record.ExitCode, res.Record.Stderr)
	}
	if !strings.Contains(res.Record.Stdout, tp.Format()) {
		t.Fatalf("TRACEPARENT %q not found in stdout %q", tp.Format(), res.Record.Stdout)
	}
	if res.Record.TraceParent != tp.Format() || res.Record.SpanID != tp.SpanID {
		t.Fatalf("exec record missing trace binding: %+v", res.Record)
	}
	if !strings.Contains(streamed.String(), tp.Format()) {
		t.Fatalf("live OnStdout callback missed TRACEPARENT")
	}
}

func TestDockerPinnedImageValidation(t *testing.T) {
	if err := ValidatePinnedImage("python:3.12-slim"); err == nil {
		t.Fatalf("expected unpinned tag to be rejected")
	}
	pinned := "python:3.12-slim@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	dr, err := NewDockerRunner(pinned, "512m", "1.0")
	if err != nil {
		t.Fatalf("expected pinned image accepted, got %v", err)
	}
	tp, _ := otel.NewTraceParent()
	args, err := dr.BuildArgs(RunSpec{StepIndex: 1, Command: "pytest", WorkDir: "/tmp/w", TraceParent: tp})
	if err != nil {
		t.Fatalf("BuildArgs: %v", err)
	}
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "TRACEPARENT="+tp.Format()) || !strings.Contains(joined, "--memory 512m") {
		t.Fatalf("unexpected docker args: %s", joined)
	}
}
