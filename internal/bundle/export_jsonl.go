package bundle

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// FlightRecordRow is one newline-delimited record emitted by ExportJSONL.
type FlightRecordRow struct {
	Kind string `json:"kind"` // "meta" | "step" | "span" | "exec" | "diff" | "telemetry"
	Data any    `json:"data"`
}

// ExportJSONL streams an entire .cbox bundle as newline-delimited JSON objects.
func ExportJSONL(r *Reader, w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)

	meta, err := r.Meta()
	if err != nil {
		return err
	}
	if err := enc.Encode(FlightRecordRow{Kind: "meta", Data: meta}); err != nil {
		return fmt.Errorf("encode meta: %w", err)
	}

	steps, err := r.Steps(0, 0)
	if err != nil {
		return err
	}
	for _, s := range steps {
		if err := enc.Encode(FlightRecordRow{Kind: "step", Data: s}); err != nil {
			return fmt.Errorf("encode step %d: %w", s.Index, err)
		}
		spans, err := r.Spans(SpanFilter{StepIndex: s.Index, HasStepIndex: true})
		if err != nil {
			return err
		}
		for _, sp := range spans {
			if err := enc.Encode(FlightRecordRow{Kind: "span", Data: sp}); err != nil {
				return err
			}
		}
		execs, err := r.ExecRecords(s.Index)
		if err != nil {
			return err
		}
		for _, ex := range execs {
			if err := enc.Encode(FlightRecordRow{Kind: "exec", Data: ex}); err != nil {
				return err
			}
		}
		diffs, err := r.FileDiffs(s.Index)
		if err != nil {
			return err
		}
		for _, df := range diffs {
			if err := enc.Encode(FlightRecordRow{Kind: "diff", Data: df}); err != nil {
				return err
			}
		}
	}

	samples, err := r.Telemetry()
	if err != nil {
		return err
	}
	for _, t := range samples {
		if err := enc.Encode(FlightRecordRow{Kind: "telemetry", Data: t}); err != nil {
			return err
		}
	}
	return nil
}

// ExportStepsJSONL writes only Step records as JSONL.
func ExportStepsJSONL(steps []types.Step, w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	for _, s := range steps {
		if err := enc.Encode(s); err != nil {
			return err
		}
	}
	return nil
}
