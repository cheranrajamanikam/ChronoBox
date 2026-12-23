package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/cheranrajamanikam/ChronoBox/internal/bundle"
	"github.com/cheranrajamanikam/ChronoBox/internal/fork"
	"github.com/cheranrajamanikam/ChronoBox/internal/metrics"
	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
)

func cmdVerify(args []string) error {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	jsonOut := fs.Bool("json", false, "Emit JSON audit report")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 {
		return fmt.Errorf("usage: chronobox verify [--json] <bundle-id-or-path>")
	}

	br, err := openBundleArg(fs.Arg(0))
	if err != nil {
		return err
	}
	defer br.Close()

	audit, err := bundle.AuditBundle(br)
	if err != nil {
		return err
	}
	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(audit)
	}
	if audit.Report.Valid {
		fmt.Printf("SHA-256 MERKLE CHAIN VERIFIED: %s\n", audit.Report.BundleID)
		fmt.Printf("  Steps checked : %d (%dms)\n", audit.Report.StepsChecked, audit.Report.DurationMS)
		fmt.Printf("  Genesis hash  : %s\n", audit.Report.GenesisHash)
		fmt.Printf("  Head hash     : %s\n", audit.Report.HeadHash)
		return nil
	}
	fmt.Printf("TAMPER DETECTED: %s at Step %d\n", audit.Report.BundleID, audit.Report.FirstTampered)
	fmt.Print(audit.Markdown)
	return fmt.Errorf("merkle verification failed at step %d", audit.Report.FirstTampered)
}

func cmdInspect(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: chronobox inspect <bundle-id-or-path>")
	}
	br, err := openBundleArg(args[0])
	if err != nil {
		return err
	}
	defer br.Close()

	meta, err := br.Meta()
	if err != nil {
		return err
	}
	spans, _ := br.Spans(bundle.SpanFilter{})
	loop := metrics.AnalyzeAgentSpans(spans)
	exceptions := otel.ExtractToolExceptions(spans)
	transfers := otel.ExtractAgentTransfers(spans)

	fmt.Printf("BUNDLE: %s (%s)\n", meta.Title, meta.ID)
	fmt.Printf("  Agent / Model       : %s / %s (%s)\n", meta.AgentName, meta.Model, meta.Provider)
	fmt.Printf("  Failure / Severity  : %s / %s (crash at Step %d/%d)\n", meta.FailureCategory, meta.Severity, meta.CrashStep, meta.StepCount)
	fmt.Printf("  Peak Memory         : %.1f MB / %.1f MB limit\n", meta.PeakMemoryMB, meta.MemoryLimitMB)
	fmt.Printf("  Tokens / Cost       : %d tokens ($%.4f)\n", meta.TotalTokens, meta.EstimatedCost)
	fmt.Printf("  Spans / Exceptions  : %d spans, %d exceptions, %d agent transfers\n", len(spans), len(exceptions), len(transfers))
	fmt.Printf("  Deliberation Ratio  : %.2f (%s)\n", loop.DeliberationRatio, loop.Classification)
	fmt.Printf("  Merkle Head         : %s\n", meta.HeadHash)
	return nil
}

func cmdExport(args []string) error {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	format := fs.String("format", "jsonl", "Export format: jsonl | csv | postmortem")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 {
		return fmt.Errorf("usage: chronobox export --format jsonl|csv|postmortem <bundle-id-or-path>")
	}

	br, err := openBundleArg(fs.Arg(0))
	if err != nil {
		return err
	}
	defer br.Close()

	switch *format {
	case "jsonl":
		return bundle.ExportJSONL(br, os.Stdout)
	case "csv":
		return bundle.ExportTabularCSV(br, os.Stdout)
	case "postmortem", "md":
		meta, err := br.Meta()
		if err != nil {
			return err
		}
		steps, err := br.Steps(0, 0)
		if err != nil {
			return err
		}
		ver, _ := bundle.VerifyChain(br)
		_, err = fmt.Fprint(os.Stdout, fork.GeneratePostmortem(meta, steps, ver, nil))
		return err
	default:
		return fmt.Errorf("unsupported format %q (use jsonl, csv, or postmortem)", *format)
	}
}
