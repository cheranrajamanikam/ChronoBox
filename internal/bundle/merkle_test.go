package bundle

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

func TestCASAndMerkleTamperDetection(t *testing.T) {
	tmp := t.TempDir()
	workDir := filepath.Join(tmp, "work")
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workDir, "config.yaml"), []byte("workers: 4\nbatch: 100\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workDir, "etl.py"), []byte("print('ok')\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	bundlePath := filepath.Join(tmp, "tamper.cbox")
	w, err := Create(bundlePath, types.BundleMeta{ID: "tamper-test", Title: "Tamper Test", CreatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatal(err)
	}
	cas := NewBlobStore(w.DB())
	snap1, err := SnapshotDirectory(workDir, 1, cas)
	if err != nil {
		_ = w.Close()
		t.Fatal(err)
	}

	// Mutate workspace for step 2.
	if err := os.WriteFile(filepath.Join(workDir, "config.yaml"), []byte("workers: 0\n"), 0o644); err != nil {
		_ = w.Close()
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workDir, "out.log"), []byte("done\n"), 0o644); err != nil {
		_ = w.Close()
		t.Fatal(err)
	}
	snap2, err := SnapshotDirectory(workDir, 2, cas)
	if err != nil {
		_ = w.Close()
		t.Fatal(err)
	}

	delta := CompareSnapshots(snap1, snap2)
	if len(delta.Added) != 1 || delta.Added[0].Path != "out.log" {
		t.Fatalf("expected out.log added, got %+v", delta.Added)
	}
	if len(delta.Modified) != 1 || delta.Modified[0].Path != "config.yaml" {
		t.Fatalf("expected config.yaml modified, got %+v", delta.Modified)
	}

	s1Spans := []types.Span{{TraceID: "t1", SpanID: "s1", StepIndex: 1, Name: "step1", OperationName: "chat", StartTime: time.Now().UTC(), EndTime: time.Now().UTC()}}
	s2Execs := []types.ExecRecord{{StepIndex: 2, Timestamp: time.Now().UTC(), Command: "sed", ExitCode: 0, Stdout: "truncated"}}

	if _, err := w.AppendStep(types.Step{Index: 1, Operation: "chat", Status: "ok", FSRoot: snap1.RootHash}, s1Spans, nil, nil, &snap1, nil); err != nil {
		_ = w.Close()
		t.Fatal(err)
	}
	if _, err := w.AppendStep(types.Step{Index: 2, Operation: "execute_tool", Status: "ok", FSRoot: snap2.RootHash}, nil, s2Execs, nil, &snap2, nil); err != nil {
		_ = w.Close()
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	// Clean verification must succeed.
	r, err := Open(bundlePath)
	if err != nil {
		t.Fatal(err)
	}
	rep, err := VerifyChain(r)
	if err != nil {
		_ = r.Close()
		t.Fatal(err)
	}
	if !rep.Valid || rep.StepsChecked != 2 {
		_ = r.Close()
		t.Fatalf("expected valid 2-step chain, got %+v", rep)
	}

	// Tamper directly with exec_records in SQLite.
	if _, err := r.DB().Exec(`UPDATE exec_records SET stdout = 'forged-output' WHERE step_index = 2`); err != nil {
		_ = r.Close()
		t.Fatal(err)
	}

	audit, err := AuditBundle(r)
	_ = r.Close()
	if err != nil {
		t.Fatal(err)
	}
	if audit.Report.Valid {
		t.Fatalf("expected tamper detection to fail after SQL mutation")
	}
	if audit.Report.FirstTampered != 2 {
		t.Fatalf("expected first tampered step 2, got %d", audit.Report.FirstTampered)
	}
	if !strings.Contains(audit.Markdown, "TAMPER DETECTED") {
		t.Fatalf("expected Markdown audit report to mention TAMPER DETECTED")
	}
}
