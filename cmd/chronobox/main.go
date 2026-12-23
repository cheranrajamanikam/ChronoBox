package main

import (
	"fmt"
	"os"
)

const version = "1.0.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(0)
	}
	cmd := os.Args[1]
	args := os.Args[2:]

	var err error
	switch cmd {
	case "serve":
		err = cmdServe(args)
	case "record":
		err = cmdRecord(args)
	case "replay":
		err = cmdReplay(args)
	case "diff":
		err = cmdDiff(args)
	case "fork":
		err = cmdFork(args)
	case "verify":
		err = cmdVerify(args)
	case "inspect":
		err = cmdInspect(args)
	case "export":
		err = cmdExport(args)
	case "version", "--version", "-v":
		fmt.Printf("chronobox v%s (zero-api-key deterministic agent flight recorder)\n", version)
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", cmd)
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "chronobox %s failed: %v\n", cmd, err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Print(`ChronoBox — Deterministic AI Agent Flight Recorder & Time-Travel Debugger

Usage:
  chronobox <command> [flags]

Commands:
  serve     Start the ChronoBox Studio UI, REST API (:8080), and OTLP receiver (:4318)
  record    Record an agent run into a Merkle-sealed .cbox flight-recorder bundle
  replay    Deterministically replay a .cbox bundle at $0 API cost
  diff      Detect 4-signal divergence between two .cbox bundles
  fork      Branch a .cbox trajectory from Step K with a prompt, file, or tool patch
  verify    Cryptographically verify the chained SHA-256 Merkle chain of a bundle
  inspect   Inspect bundle metadata, OTel gen_ai.* spans, and exec.jsonl logs
  export    Export a .cbox bundle to JSONL, tabular CSV, or Markdown postmortem
  version   Print version information
`)
}
