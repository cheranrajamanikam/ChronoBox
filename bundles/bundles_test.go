package bundles

import (
	"testing"

	"github.com/cheranrajamanikam/ChronoBox/internal/bundle"
	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
)

func TestAllTenEmbeddedBundlesMerkleAndTelemetry(t *testing.T) {
	ids := EmbeddedIDs()
	if len(ids) != 10 {
		t.Fatalf("expected exactly 10 embedded .cbox bundles, got %d: %v", len(ids), ids)
	}
	cacheDir := t.TempDir()

	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			p, err := MaterializeOne(id, cacheDir)
			if err != nil {
				t.Fatalf("MaterializeOne(%s): %v", id, err)
			}
			r, err := bundle.Open(p)
			if err != nil {
				t.Fatalf("bundle.Open(%s): %v", id, err)
			}
			defer func() { _ = r.Close() }()

			rep, err := bundle.VerifyChain(r)
			if err != nil {
				t.Fatalf("VerifyChain: %v", err)
			}
			if !rep.Valid {
				t.Fatalf("bundle %s failed Merkle verification at step %d: %+v", id, rep.FirstTampered, rep.Findings)
			}
			if rep.StepsChecked < 20 {
				t.Fatalf("expected >=20 steps in %s, got %d", id, rep.StepsChecked)
			}

			spans, err := r.Spans(bundle.SpanFilter{})
			if err != nil || len(spans) != rep.StepsChecked {
				t.Fatalf("expected %d spans, got %d err=%v", rep.StepsChecked, len(spans), err)
			}
			exs := otel.ExtractToolExceptions(spans)
			if len(exs) == 0 {
				t.Fatalf("expected at least 1 gen_ai.execute_tool.exception event in %s", id)
			}
			diffs, err := r.FileDiffs(0)
			if err != nil || len(diffs) == 0 {
				t.Fatalf("expected at least 1 FS diff in %s, got %d err=%v", id, len(diffs), err)
			}
			tel, err := r.Telemetry()
			if err != nil || len(tel) != rep.StepsChecked {
				t.Fatalf("expected %d telemetry samples, got %d err=%v", rep.StepsChecked, len(tel), err)
			}
		})
	}
}
