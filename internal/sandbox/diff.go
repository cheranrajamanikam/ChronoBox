package sandbox

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// ComputeLineDiff computes a unified Myers-style line diff with 3 lines of context
// between oldContent and newContent for the given path.
func ComputeLineDiff(stepIndex int, path, oldContent, newContent string) types.FileDiff {
	oldHash := sha256Text(oldContent)
	newHash := sha256Text(newContent)
	changeType := "modified"
	if oldContent == "" && newContent != "" {
		changeType = "added"
		oldHash = ""
	} else if oldContent != "" && newContent == "" {
		changeType = "deleted"
		newHash = ""
	}

	oldLines := splitLines(oldContent)
	newLines := splitLines(newContent)
	ops := lcsDiff(oldLines, newLines)

	var additions, deletions int
	for _, op := range ops {
		if op.Type == "add" {
			additions++
		} else if op.Type == "del" {
			deletions++
		}
	}

	hunks := buildHunks(ops, 3)
	df := types.FileDiff{
		StepIndex:  stepIndex,
		Path:       path,
		ChangeType: changeType,
		OldHash:    oldHash,
		NewHash:    newHash,
		Additions:  additions,
		Deletions:  deletions,
		Hunks:      hunks,
	}
	df.UnifiedText = FormatUnifiedDiff(df)
	return df
}

// FormatUnifiedDiff renders a FileDiff in standard unified diff notation.
func FormatUnifiedDiff(df types.FileDiff) string {
	var b strings.Builder
	oldName := "a/" + df.Path
	newName := "b/" + df.Path
	if df.ChangeType == "added" {
		oldName = "/dev/null"
	} else if df.ChangeType == "deleted" {
		newName = "/dev/null"
	}
	fmt.Fprintf(&b, "--- %s\n+++ %s\n", oldName, newName)
	for _, h := range df.Hunks {
		fmt.Fprintf(&b, "%s\n", h.Header)
		for _, ln := range h.Lines {
			switch ln.Type {
			case "add":
				b.WriteByte('+')
			case "del":
				b.WriteByte('-')
			default:
				b.WriteByte(' ')
			}
			b.WriteString(ln.Content)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.TrimSuffix(s, "\n")
	return strings.Split(s, "\n")
}

// lcsDiff produces edit ops using dynamic-programming LCS (clean Myers-equivalent minimal edit script).
func lcsDiff(a, b []string) []types.DiffLine {
	m, n := len(a), len(b)
	// Fast guard for very large files: fall back to prefix/suffix diffing.
	if m*n > 250000 {
		return prefixSuffixDiff(a, b)
	}
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}
	for i := m - 1; i >= 0; i-- {
		for j := n - 1; j >= 0; j-- {
			if a[i] == b[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}

	var ops []types.DiffLine
	i, j := 0, 0
	for i < m && j < n {
		if a[i] == b[j] {
			ops = append(ops, types.DiffLine{Type: "context", OldLine: i + 1, NewLine: j + 1, Content: a[i]})
			i++
			j++
		} else if dp[i+1][j] >= dp[i][j+1] {
			ops = append(ops, types.DiffLine{Type: "del", OldLine: i + 1, Content: a[i]})
			i++
		} else {
			ops = append(ops, types.DiffLine{Type: "add", NewLine: j + 1, Content: b[j]})
			j++
		}
	}
	for i < m {
		ops = append(ops, types.DiffLine{Type: "del", OldLine: i + 1, Content: a[i]})
		i++
	}
	for j < n {
		ops = append(ops, types.DiffLine{Type: "add", NewLine: j + 1, Content: b[j]})
		j++
	}
	return ops
}

func prefixSuffixDiff(a, b []string) []types.DiffLine {
	var ops []types.DiffLine
	p := 0
	for p < len(a) && p < len(b) && a[p] == b[p] {
		ops = append(ops, types.DiffLine{Type: "context", OldLine: p + 1, NewLine: p + 1, Content: a[p]})
		p++
	}
	s := 0
	for s < len(a)-p && s < len(b)-p && a[len(a)-1-s] == b[len(b)-1-s] {
		s++
	}
	for i := p; i < len(a)-s; i++ {
		ops = append(ops, types.DiffLine{Type: "del", OldLine: i + 1, Content: a[i]})
	}
	for j := p; j < len(b)-s; j++ {
		ops = append(ops, types.DiffLine{Type: "add", NewLine: j + 1, Content: b[j]})
	}
	for k := s; k > 0; k-- {
		ai := len(a) - k
		bi := len(b) - k
		ops = append(ops, types.DiffLine{Type: "context", OldLine: ai + 1, NewLine: bi + 1, Content: a[ai]})
	}
	return ops
}

func buildHunks(ops []types.DiffLine, ctxLines int) []types.DiffHunk {
	var changeIdx []int
	for i, op := range ops {
		if op.Type != "context" {
			changeIdx = append(changeIdx, i)
		}
	}
	if len(changeIdx) == 0 {
		return nil
	}

	var hunks []types.DiffHunk
	groupStart := maxInt(0, changeIdx[0]-ctxLines)
	groupEnd := minInt(len(ops)-1, changeIdx[0]+ctxLines)

	emit := func(start, end int) {
		slice := ops[start : end+1]
		oldStart, newStart := 0, 0
		oldCount, newCount := 0, 0
		for _, ln := range slice {
			if ln.OldLine > 0 && oldStart == 0 {
				oldStart = ln.OldLine
			}
			if ln.NewLine > 0 && newStart == 0 {
				newStart = ln.NewLine
			}
			if ln.Type == "context" || ln.Type == "del" {
				oldCount++
			}
			if ln.Type == "context" || ln.Type == "add" {
				newCount++
			}
		}
		if oldStart == 0 && oldCount == 0 {
			oldStart = 0
		}
		if newStart == 0 && newCount == 0 {
			newStart = 0
		}
		hunks = append(hunks, types.DiffHunk{
			OldStart: oldStart,
			OldLines: oldCount,
			NewStart: newStart,
			NewLines: newCount,
			Header:   fmt.Sprintf("@@ -%d,%d +%d,%d @@", oldStart, oldCount, newStart, newCount),
			Lines:    append([]types.DiffLine(nil), slice...),
		})
	}

	for _, idx := range changeIdx[1:] {
		s := maxInt(0, idx-ctxLines)
		e := minInt(len(ops)-1, idx+ctxLines)
		if s <= groupEnd+1 {
			if e > groupEnd {
				groupEnd = e
			}
		} else {
			emit(groupStart, groupEnd)
			groupStart = s
			groupEnd = e
		}
	}
	emit(groupStart, groupEnd)
	return hunks
}

func sha256Text(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
