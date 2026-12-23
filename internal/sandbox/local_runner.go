package sandbox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// LocalRunner executes sandboxed commands inside an isolated local workspace directory
// across Windows, macOS, and Linux with W3C TRACEPARENT/BAGGAGE propagation.
type LocalRunner struct {
	BaseWorkDir string
}

// NewLocalRunner creates a portable local workspace runner rooted at baseWorkDir.
func NewLocalRunner(baseWorkDir string) *LocalRunner {
	return &LocalRunner{BaseWorkDir: baseWorkDir}
}

func (r *LocalRunner) Name() string {
	return "local"
}

// Run executes spec.Command inside spec.WorkDir (or BaseWorkDir) capturing stdout/stderr and exit code.
func (r *LocalRunner) Run(ctx context.Context, spec RunSpec) (ExecResult, error) {
	workDir := spec.WorkDir
	if workDir == "" {
		workDir = r.BaseWorkDir
	}
	if workDir != "" {
		if err := os.MkdirAll(workDir, 0o755); err != nil {
			return ExecResult{}, fmt.Errorf("create sandbox workdir %s: %w", workDir, err)
		}
	}

	runCtx := ctx
	var cancel context.CancelFunc
	if spec.Timeout > 0 {
		runCtx, cancel = context.WithTimeout(ctx, spec.Timeout)
		defer cancel()
	}

	cmd := exec.CommandContext(runCtx, spec.Command, spec.Args...)
	if workDir != "" {
		cmd.Dir = workDir
	}
	cmd.Env = BuildProcessEnv(spec, os.Environ())

	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = &callbackWriter{buf: &stdoutBuf, cb: spec.OnStdout}
	cmd.Stderr = &callbackWriter{buf: &stderrBuf, cb: spec.OnStderr}

	start := time.Now()
	err := cmd.Run()
	durMS := time.Since(start).Milliseconds()

	exitCode := 0
	timedOut := errors.Is(runCtx.Err(), context.DeadlineExceeded)
	oomKilled := false
	signalSent := ""

	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
			if exitCode == 137 {
				oomKilled = true
			}
		} else if timedOut {
			exitCode = 124
			signalSent = "SIGKILL"
		} else {
			return ExecResult{}, fmt.Errorf("run %s: %w", spec.Command, err)
		}
	}
	if timedOut && signalSent == "" {
		signalSent = "SIGKILL"
	}

	tpStr := ""
	if tpErr := spec.TraceParent.Validate(); tpErr == nil {
		tpStr = spec.TraceParent.Format()
	}

	rec := types.ExecRecord{
		StepIndex:   spec.StepIndex,
		Timestamp:   start.UTC(),
		Command:     spec.Command,
		Args:        append([]string(nil), spec.Args...),
		Cwd:         workDir,
		Stdout:      stdoutBuf.String(),
		Stderr:      stderrBuf.String(),
		ExitCode:    exitCode,
		DurationMS:  durMS,
		TraceID:     spec.TraceParent.TraceID,
		SpanID:      spec.TraceParent.SpanID,
		TraceParent: tpStr,
		OOMKilled:   oomKilled,
	}

	return ExecResult{
		Record:     rec,
		TimedOut:   timedOut,
		SignalSent: signalSent,
	}, nil
}

type callbackWriter struct {
	buf *bytes.Buffer
	cb  func([]byte)
}

func (w *callbackWriter) Write(p []byte) (int, error) {
	n, err := w.buf.Write(p)
	if w.cb != nil && n > 0 {
		cp := make([]byte, n)
		copy(cp, p[:n])
		w.cb(cp)
	}
	return n, err
}
