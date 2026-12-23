package bundle

import (
	"fmt"
	"strings"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// TamperAuditReport wraps VerifyReport with affected components and formatted Markdown output.
type TamperAuditReport struct {
	Report             types.VerifyReport `json:"report"`
	AffectedComponents []string           `json:"affected_components,omitempty"`
	Markdown           string             `json:"markdown"`
}

// AuditBundle runs Merkle chain verification and produces a human-readable audit report.
func AuditBundle(r *Reader) (*TamperAuditReport, error) {
	rep, err := VerifyChain(r)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool)
	var comps []string
	for _, f := range rep.Findings {
		if !seen[f.Field] {
			seen[f.Field] = true
			comps = append(comps, f.Field)
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# ChronoBox Merkle Integrity Audit: `%s`\n\n", rep.BundleID)
	if rep.Valid {
		fmt.Fprintf(&b, "- **Status:** `SHA-256 VERIFIED` (%d steps checked in %dms)\n", rep.StepsChecked, rep.DurationMS)
		fmt.Fprintf(&b, "- **Genesis Hash:** `%s`\n", rep.GenesisHash)
		fmt.Fprintf(&b, "- **Head Hash:** `%s`\n", rep.HeadHash)
	} else {
		fmt.Fprintf(&b, "- **Status:** `TAMPER DETECTED` at **Step %d**\n", rep.FirstTampered)
		fmt.Fprintf(&b, "- **Steps Checked:** %d (%dms)\n", rep.StepsChecked, rep.DurationMS)
		fmt.Fprintf(&b, "- **Affected Fields:** %s\n\n", strings.Join(comps, ", "))
		b.WriteString("| Step | Field | Expected | Actual | Detail |\n")
		b.WriteString("|------|-------|----------|--------|--------|\n")
		for _, f := range rep.Findings {
			fmt.Fprintf(&b, "| %d | `%s` | `%s` | `%s` | %s |\n",
				f.StepIndex, f.Field, shortHash(f.Expected), shortHash(f.Actual), f.Message)
		}
	}

	return &TamperAuditReport{
		Report:             *rep,
		AffectedComponents: comps,
		Markdown:           b.String(),
	}, nil
}

func shortHash(h string) string {
	if len(h) <= 12 {
		return h
	}
	return h[:12] + "…"
}
