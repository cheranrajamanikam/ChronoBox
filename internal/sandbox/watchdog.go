package sandbox

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"time"
)

// WatchdogOutcome summarizes whether a command completed normally or required escalation.
type WatchdogOutcome struct {
	Err        error
	TimedOut   bool
	SignalSent string
	Duration   time.Duration
}

// RunWithWatchdog executes cmd with a timeout watchdog that sends SIGTERM first (POSIX)
// and escalates to SIGKILL after gracePeriod if the process does not exit.
func RunWithWatchdog(ctx context.Context, cmd *exec.Cmd, timeout, gracePeriod time.Duration) WatchdogOutcome {
	if gracePeriod <= 0 {
		gracePeriod = 250 * time.Millisecond
	}
	start := time.Now()
	if err := cmd.Start(); err != nil {
		return WatchdogOutcome{Err: err, Duration: time.Since(start)}
	}

	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	var timerC <-chan time.Time
	var timer *time.Timer
	if timeout > 0 {
		timer = time.NewTimer(timeout)
		defer timer.Stop()
		timerC = timer.C
	}

	select {
	case err := <-done:
		return WatchdogOutcome{Err: err, Duration: time.Since(start)}
	case <-ctx.Done():
		sig := escalateStop(cmd.Process, done, gracePeriod)
		return WatchdogOutcome{
			Err:        ctx.Err(),
			TimedOut:   errors.Is(ctx.Err(), context.DeadlineExceeded),
			SignalSent: sig,
			Duration:   time.Since(start),
		}
	case <-timerC:
		sig := escalateStop(cmd.Process, done, gracePeriod)
		return WatchdogOutcome{
			Err:        context.DeadlineExceeded,
			TimedOut:   true,
			SignalSent: sig,
			Duration:   time.Since(start),
		}
	}
}

func escalateStop(proc *os.Process, done <-chan error, grace time.Duration) string {
	if proc == nil {
		return ""
	}
	if runtime.GOOS != "windows" {
		_ = proc.Signal(syscall.SIGTERM)
		t := time.NewTimer(grace)
		defer t.Stop()
		select {
		case <-done:
			return "SIGTERM"
		case <-t.C:
			_ = proc.Kill()
			<-done
			return "SIGTERM->SIGKILL"
		}
	}
	// Windows lacks POSIX SIGTERM for arbitrary child processes; terminate directly.
	_ = proc.Kill()
	select {
	case <-done:
	case <-time.After(grace):
	}
	return "SIGKILL"
}
