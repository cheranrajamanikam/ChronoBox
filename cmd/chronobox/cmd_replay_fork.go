package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/cheranrajamanikam/ChronoBox/internal/bundle"
	"github.com/cheranrajamanikam/ChronoBox/internal/fork"
	"github.com/cheranrajamanikam/ChronoBox/internal/replay"
	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// extraBundleOpener resolves embedded bundle IDs (wired in bundles/embed.go at Commit 92).
var extraBundleOpener func(idOrPath string) (*bundle.Reader, error)

func openBundleArg(arg string) (*bundle.Reader, error) {
	if _, err := os.Stat(arg); err == nil {
		return bundle.Open(arg)
	}
	if extraBundleOpener != nil {
		return extraBundleOpener(arg)
	}
	return bundle.Open(arg)
}

func cmdReplay(args []string) error {
	fs := flag.NewFlagSet("replay", flag.ContinueOnError)
	pace := fs.String("pace", "instant", "Replay pace: instant | realtime | step-gated")
	jsonOut := fs.Bool("json", false, "Emit JSON output")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 {
		return fmt.Errorf("usage: chronobox replay [--pace instant] <bundle-id-or-path>")
	}

	br, err := openBundleArg(fs.Arg(0))
	if err != nil {
		return err
	}
	defer br.Close()

	res, err := replay.NewOrchestrator().Run(context.Background(), br, replay.ReplayOptions{
		Pace: types.ReplayPace(*pace),
	})
	if err != nil {
		return err
	}
	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(res)
	}
	fmt.Printf("REPLAY COMPLETE: %s\n", res.BundleID)
	fmt.Printf("  Steps replayed : %d / %d\n", res.StepsReplayed, res.TotalSteps)
	fmt.Printf("  Merkle chain   : %v\n", res.MerkleVerified)
	fmt.Printf("  Replay cost    : $0.00 (saved $%.4f)\n", res.CostSavedUSD)
	fmt.Printf("  Elapsed        : %dms (pace=%s)\n", res.DurationMS, res.Pace)
	return nil
}

func cmdDiff(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: chronobox diff <expected-bundle> <actual-bundle>")
	}
	ra, err := openBundleArg(args[0])
	if err != nil {
		return err
	}
	defer ra.Close()
	rb, err := openBundleArg(args[1])
	if err != nil {
		return err
	}
	defer rb.Close()

	meta, err := ra.Meta()
	if err != nil {
		return err
	}
	sa, err := ra.Steps(0, 0)
	if err != nil {
		return err
	}
	sb, err := rb.Steps(0, 0)
	if err != nil {
		return err
	}
	rep := replay.CompareTrajectories(meta.ID, sa, sb)
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}

func cmdFork(args []string) error {
	fs := flag.NewFlagSet("fork", flag.ContinueOnError)
	stepK := fs.Int("step", 0, "Step K to fork from (defaults to crash step)")
	patchPrompt := fs.String("prompt", "", "Append directive to prompt at Step K")
	patchFile := fs.String("file", "", "File path to patch at Step K")
	patchContent := fs.String("content", "", "New file content for --file patch")
	label := fs.String("label", "", "Branch label")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 {
		return fmt.Errorf("usage: chronobox fork [--step K] [--prompt text] <bundle-id-or-path>")
	}

	br, err := openBundleArg(fs.Arg(0))
	if err != nil {
		return err
	}
	defer br.Close()

	var patches []types.ForkPatch
	if *patchPrompt != "" {
		patches = append(patches, types.ForkPatch{Type: "prompt", MessageAppend: *patchPrompt})
	}
	if *patchFile != "" {
		patches = append(patches, types.ForkPatch{Type: "file", FilePath: *patchFile, FileContent: *patchContent})
	}

	res, err := fork.NewEngine().ExecuteFork(context.Background(), br, types.ForkRequest{
		ForkStep: *stepK,
		Label:    *label,
		Patches:  patches,
	}, nil)
	if err != nil {
		return err
	}
	fmt.Printf("FORK %s (%s)\n", res.ForkID, res.Outcome)
	fmt.Printf("  Branched at    : Step %d\n", res.ForkStep)
	fmt.Printf("  Summary        : %s\n", res.DiffSummary)
	fmt.Printf("  Original head  : %s\n", res.OriginalHead[:16])
	fmt.Printf("  Forked head    : %s\n", res.ForkedHead[:16])
	fmt.Printf("  Cost saved     : $%.4f (replay cost $0.00)\n", res.CostDelta.CostSavedUSD)
	return nil
}
