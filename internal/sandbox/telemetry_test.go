package sandbox

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestCgroupV2ParserAndTelemetrySampler(t *testing.T) {
	cgDir := t.TempDir()
	files := map[string]string{
		"memory.current": "536870912\n",
		"memory.peak":    "540016640\n",
		"memory.max":     "536870912\n",
		"memory.events":  "low 0\nhigh 12\nmax 4\noom 2\noom_kill 1\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(cgDir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	stats, err := ReadCgroupV2Memory(cgDir)
	if err != nil {
		t.Fatalf("ReadCgroupV2Memory: %v", err)
	}
	if stats.CurrentMB != 512 || stats.LimitMB != 512 || stats.OOMKills != 1 || stats.OOMEvents != 2 {
		t.Fatalf("unexpected cgroup stats: %+v", stats)
	}

	sampler := NewSampler(10*time.Millisecond, 512)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	sampler.Start(ctx, 1)
	if len(sampler.Samples()) == 0 || sampler.PeakRSSMB() <= 0 {
		t.Fatalf("expected non-empty runtime telemetry samples")
	}
}

func TestWatchdogTimeoutEscalation(t *testing.T) {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("ping", "-n", "10", "127.0.0.1")
	} else {
		cmd = exec.Command("sleep", "10")
	}
	out := RunWithWatchdog(context.Background(), cmd, 80*time.Millisecond, 50*time.Millisecond)
	if !out.TimedOut {
		t.Fatalf("expected TimedOut=true, got %+v", out)
	}
	if out.SignalSent == "" {
		t.Fatalf("expected kill signal recorded, got %+v", out)
	}
}
