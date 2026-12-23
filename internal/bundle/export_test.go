package bundle

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

func TestJSONLAndTabularExporters(t *testing.T) {
	path := filepath.Join(t.TempDir(), "export.cbox")
	now := time.Now().UTC()
	w, err := Create(path, types.BundleMeta{
		ID:        "export-demo",
		Title:     "Export Demo",
		AgentName: "coder",
		Model:     "claude-sonnet-4",
		CreatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 2; i++ {
		st := types.Step{
			Index:        i,
			Timestamp:    now.Add(time.Duration(i) * time.Second),
			Operation:    "chat",
			AgentName:    "coder",
			Model:        "claude-sonnet-4",
			Status:       "ok",
			InputTokens:  200,
			OutputTokens: 80,
			DurationMS:   400,
			MemoryMB:     150.5,
			CostUSD:      0.005,
			PromptHash:   HashBytes([]byte("p")),
		}
		if _, err := w.AppendStep(st, nil, nil, nil, nil, &types.TelemetrySample{StepIndex: i, Timestamp: st.Timestamp, RSSMB: 150.5}); err != nil {
			_ = w.Close()
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	r, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()

	var jsonlBuf bytes.Buffer
	if err := ExportJSONL(r, &jsonlBuf); err != nil {
		t.Fatalf("ExportJSONL: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(jsonlBuf.String()), "\n")
	if len(lines) != 5 { // 1 meta + 2 steps + 2 telemetry
		t.Fatalf("expected 5 JSONL lines, got %d", len(lines))
	}
	var first FlightRecordRow
	if err := json.Unmarshal([]byte(lines[0]), &first); err != nil || first.Kind != "meta" {
		t.Fatalf("expected meta first line, got %q err=%v", lines[0], err)
	}

	var csvBuf bytes.Buffer
	if err := ExportTabularCSV(r, &csvBuf); err != nil {
		t.Fatalf("ExportTabularCSV: %v", err)
	}
	records, err := csv.NewReader(&csvBuf).ReadAll()
	if err != nil {
		t.Fatalf("parse CSV: %v", err)
	}
	if len(records) != 3 { // header + 2 steps
		t.Fatalf("expected 3 CSV rows, got %d", len(records))
	}
	if len(records[0]) != len(ArrowSchema()) {
		t.Fatalf("CSV header column count %d != ArrowSchema %d", len(records[0]), len(ArrowSchema()))
	}
}
