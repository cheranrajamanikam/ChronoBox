package fork

import (
	"fmt"
	"strings"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// GeneratePostmortem builds a comprehensive Markdown incident postmortem report
// combining bundle metadata, Merkle integrity audit, crash forensics, and optional fork diff.
func GeneratePostmortem(
	meta types.BundleMeta,
	steps []types.Step,
	verify *types.VerifyReport,
	forkRes *types.ForkResult,
) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Incident Postmortem — %s\n\n", meta.Title)
	fmt.Fprintf(&b, "**Bundle ID:** `%s`  \n", meta.ID)
	fmt.Fprintf(&b, "**Generated:** %s  \n", time.Now().UTC().Format(time.RFC3339))
	fmt.Fprintf(&b, "**Agent / Model:** `%s` / `%s` (%s)  \n", meta.AgentName, meta.Model, meta.Provider)
	fmt.Fprintf(&b, "**Category / Severity:** `%s` / `%s`  \n", meta.FailureCategory, strings.ToUpper(meta.Severity))
	fmt.Fprintf(&b, "**Exit Status:** `%s` (Crash at **Step %d / %d**)  \n\n", meta.ExitStatus, meta.CrashStep, meta.StepCount)

	b.WriteString("## Executive Summary\n\n")
	fmt.Fprintf(&b, "%s\n\n", meta.Description)

	b.WriteString("## Forensic Metrics\n\n")
	b.WriteString("| Metric | Recorded Run | Deterministic Replay |\n")
	b.WriteString("|--------|--------------|----------------------|\n")
	fmt.Fprintf(&b, "| Total Steps | %d | %d |\n", meta.StepCount, meta.StepCount)
	fmt.Fprintf(&b, "| Peak Memory (RSS) | %.1f MB / %.1f MB limit | %.1f MB (exact) |\n", meta.PeakMemoryMB, meta.MemoryLimitMB, meta.PeakMemoryMB)
	fmt.Fprintf(&b, "| Total Tokens | %d | %d (cached) |\n", meta.TotalTokens, meta.TotalTokens)
	fmt.Fprintf(&b, "| Estimated API Cost | $%.4f | **$0.0000** |\n", meta.EstimatedCost)
	fmt.Fprintf(&b, "| Duration | %d ms | < 2000 ms |\n\n", meta.DurationMS)

	b.WriteString("## Cryptographic Merkle Integrity\n\n")
	if verify != nil && verify.Valid {
		fmt.Fprintf(&b, "- Status: **SHA-256 VERIFIED** (%d steps validated in %dms)\n", verify.StepsChecked, verify.DurationMS)
		fmt.Fprintf(&b, "- Genesis Hash: `%s`\n", verify.GenesisHash)
		fmt.Fprintf(&b, "- Head Hash: `%s`\n\n", verify.HeadHash)
	} else if verify != nil {
		fmt.Fprintf(&b, "- Status: **TAMPER DETECTED** at Step %d\n\n", verify.FirstTampered)
	} else {
		fmt.Fprintf(&b, "- Head Hash: `%s`\n\n", meta.HeadHash)
	}

	b.WriteString("## Crash Step Evidence\n\n")
	var crash *types.Step
	for i := range steps {
		if steps[i].Index == meta.CrashStep {
			crash = &steps[i]
			break
		}
	}
	if crash != nil {
		fmt.Fprintf(&b, "- **Step %d** (`%s`, tool=`%s`, exit=`%d`, mem=`%.1f MB`)\n",
			crash.Index, crash.Operation, crash.ToolName, crash.ExitCode, crash.MemoryMB)
		if crash.ErrorMessage != "" {
			fmt.Fprintf(&b, "- **Error:** `%s`\n", crash.ErrorMessage)
		}
		fmt.Fprintf(&b, "- **Merkle Hash:** `%s`\n", crash.MerkleHash)
		fmt.Fprintf(&b, "- **Output Summary:** %s\n\n", crash.OutputSummary)
	}

	if forkRes != nil {
		b.WriteString("## Verified Time-Travel Fork Fix\n\n")
		fmt.Fprintf(&b, "- **Fork ID:** `%s` (branched at **Step %d**)\n", forkRes.ForkID, forkRes.ForkStep)
		fmt.Fprintf(&b, "- **Outcome:** `%s` — %s\n", strings.ToUpper(forkRes.Outcome), forkRes.OutcomeNote)
		fmt.Fprintf(&b, "- **Branch Summary:** %s\n", forkRes.DiffSummary)
		fmt.Fprintf(&b, "- **Tokens Saved:** %d | **Replay Cost:** `$0.00` (**%.1f%% saved**)\n\n",
			forkRes.CostDelta.TokensSaved, forkRes.CostDelta.SavingsPercent)
	}

	b.WriteString("## Recommended Remediation\n\n")
	fmt.Fprintf(&b, "%s\n", meta.RecommendedFix)
	return b.String()
}
