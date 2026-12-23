package sandbox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

var pinnedDigestRe = regexp.MustCompile(`^[a-z0-9.\-_/:]+@sha256:[0-9a-f]{64}$`)

// ErrUnpinnedImage is returned when a Docker image lacks an immutable @sha256 digest.
var ErrUnpinnedImage = errors.New("docker image must be pinned with an immutable @sha256:<64-hex> digest")

// ValidatePinnedImage enforces immutable SHA-256 digest pinning for reproducible sandboxes.
func ValidatePinnedImage(image string) error {
	trimmed := strings.TrimSpace(image)
	if !pinnedDigestRe.MatchString(trimmed) {
		return fmt.Errorf("%w: got %q", ErrUnpinnedImage, image)
	}
	return nil
}

// DockerRunner executes commands inside a constrained Docker container with pinned image digests.
type DockerRunner struct {
	Image       string
	MemoryLimit string // e.g. "512m"
	CPUs        string // e.g. "1.0"
	NetworkMode string // default "none"
	Binary      string // default "docker"
}

// NewDockerRunner validates image pinning and returns a DockerRunner.
func NewDockerRunner(image, memoryLimit, cpus string) (*DockerRunner, error) {
	if err := ValidatePinnedImage(image); err != nil {
		return nil, err
	}
	if memoryLimit == "" {
		memoryLimit = "512m"
	}
	if cpus == "" {
		cpus = "1.0"
	}
	return &DockerRunner{
		Image:       image,
		MemoryLimit: memoryLimit,
		CPUs:        cpus,
		NetworkMode: "none",
		Binary:      "docker",
	}, nil
}

func (d *DockerRunner) Name() string {
	return "docker"
}

// BuildArgs generates deterministic `docker run` arguments with cgroup limits and W3C trace env.
func (d *DockerRunner) BuildArgs(spec RunSpec) ([]string, error) {
	if err := ValidatePinnedImage(d.Image); err != nil {
		return nil, err
	}
	args := []string{
		"run", "--rm",
		"--memory", d.MemoryLimit,
		"--memory-swap", d.MemoryLimit,
		"--cpus", d.CPUs,
		"--network", d.NetworkMode,
		"--workdir", "/workspace",
	}
	if spec.WorkDir != "" {
		args = append(args, "-v", spec.WorkDir+":/workspace")
	}
	envList := BuildProcessEnv(spec, nil)
	for _, kv := range envList {
		up := strings.ToUpper(kv)
		if strings.HasPrefix(up, "TRACEPARENT=") || strings.HasPrefix(up, "BAGGAGE=") {
			args = append(args, "-e", kv)
		}
	}
	for _, kv := range spec.Env {
		args = append(args, "-e", kv)
	}
	args = append(args, d.Image, spec.Command)
	args = append(args, spec.Args...)
	return args, nil
}

// Run executes spec inside Docker and captures stdout/stderr/exit status.
func (d *DockerRunner) Run(ctx context.Context, spec RunSpec) (ExecResult, error) {
	args, err := d.BuildArgs(spec)
	if err != nil {
		return ExecResult{}, err
	}
	runCtx := ctx
	var cancel context.CancelFunc
	if spec.Timeout > 0 {
		runCtx, cancel = context.WithTimeout(ctx, spec.Timeout)
		defer cancel()
	}
	bin := d.Binary
	if bin == "" {
		bin = "docker"
	}
	cmd := exec.CommandContext(runCtx, bin, args...)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &callbackWriter{buf: &outBuf, cb: spec.OnStdout}
	cmd.Stderr = &callbackWriter{buf: &errBuf, cb: spec.OnStderr}

	start := time.Now()
	runErr := cmd.Run()
	durMS := time.Since(start).Milliseconds()

	exitCode := 0
	oom := false
	timedOut := errors.Is(runCtx.Err(), context.DeadlineExceeded)
	if runErr != nil {
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) {
			exitCode = exitErr.ExitCode()
			if exitCode == 137 {
				oom = true
			}
		} else if timedOut {
			exitCode = 124
		} else {
			return ExecResult{}, fmt.Errorf("docker run: %w", runErr)
		}
	}

	tpStr := ""
	if spec.TraceParent.Validate() == nil {
		tpStr = spec.TraceParent.Format()
	}

	return ExecResult{
		Record: types.ExecRecord{
			StepIndex:   spec.StepIndex,
			Timestamp:   start.UTC(),
			Command:     spec.Command,
			Args:        append([]string(nil), spec.Args...),
			Cwd:         "/workspace",
			Stdout:      outBuf.String(),
			Stderr:      errBuf.String(),
			ExitCode:    exitCode,
			DurationMS:  durMS,
			TraceID:     spec.TraceParent.TraceID,
			SpanID:      spec.TraceParent.SpanID,
			TraceParent: tpStr,
			OOMKilled:   oom,
		},
		TimedOut: timedOut,
	}, nil
}
