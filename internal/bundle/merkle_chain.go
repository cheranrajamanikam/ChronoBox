package bundle

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// GenesisHash computes the deterministic genesis root for a bundle ID.
func GenesisHash(bundleID string) string {
	sum := sha256.Sum256([]byte("chronobox-genesis:" + bundleID))
	return hex.EncodeToString(sum[:])
}

// ComputeStepHash implements H_n = SHA256(H_{n-1} || span_hash || fs_root || exec_hash).
func ComputeStepHash(prevHash, spanHash, fsRoot, execHash string) string {
	return stepMerkleDigest(prevHash, spanHash, fsRoot, execHash)
}

// HashSpans deterministically hashes a slice of spans for Merkle chaining.
func HashSpans(spans []types.Span) string {
	data, _ := json.Marshal(spans)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// HashExecs deterministically hashes a slice of exec records for Merkle chaining.
func HashExecs(execs []types.ExecRecord) string {
	data, _ := json.Marshal(execs)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// VerifyChain validates the chained SHA-256 Merkle step hash across every step in r.
func VerifyChain(r *Reader) (*types.VerifyReport, error) {
	start := time.Now()
	meta, err := r.Meta()
	if err != nil {
		return nil, err
	}
	steps, err := r.Steps(0, 0)
	if err != nil {
		return nil, err
	}

	report := &types.VerifyReport{
		BundleID:      meta.ID,
		Valid:         true,
		StepsChecked:  len(steps),
		GenesisHash:   meta.GenesisHash,
		HeadHash:      meta.HeadHash,
		FirstTampered: -1,
		CheckedAt:     time.Now().UTC(),
	}

	expectedGenesis := GenesisHash(meta.ID)
	if meta.GenesisHash == "" {
		meta.GenesisHash = expectedGenesis
		report.GenesisHash = expectedGenesis
	}

	prev := meta.GenesisHash
	for _, s := range steps {
		if s.PrevHash != prev {
			report.Valid = false
			if report.FirstTampered == -1 {
				report.FirstTampered = s.Index
			}
			report.Findings = append(report.Findings, types.TamperFinding{
				StepIndex: s.Index,
				Field:     "prev_hash",
				Expected:  prev,
				Actual:    s.PrevHash,
				Message:   fmt.Sprintf("step %d prev_hash breaks Merkle chain continuity", s.Index),
			})
		}

		// Re-hash underlying persisted spans and exec records to detect out-of-band SQL edits.
		spans, err := r.Spans(SpanFilter{StepIndex: s.Index, HasStepIndex: true})
		if err == nil && len(spans) > 0 {
			actualSpanHash := HashSpans(spans)
			if s.SpanHash != actualSpanHash {
				report.Valid = false
				if report.FirstTampered == -1 {
					report.FirstTampered = s.Index
				}
				report.Findings = append(report.Findings, types.TamperFinding{
					StepIndex: s.Index,
					Field:     "span_hash",
					Expected:  s.SpanHash,
					Actual:    actualSpanHash,
					Message:   fmt.Sprintf("step %d span payload modified after sealing", s.Index),
				})
			}
		}

		execs, err := r.ExecRecords(s.Index)
		if err == nil && len(execs) > 0 {
			actualExecHash := HashExecs(execs)
			if s.ExecHash != actualExecHash {
				report.Valid = false
				if report.FirstTampered == -1 {
					report.FirstTampered = s.Index
				}
				report.Findings = append(report.Findings, types.TamperFinding{
					StepIndex: s.Index,
					Field:     "exec_hash",
					Expected:  s.ExecHash,
					Actual:    actualExecHash,
					Message:   fmt.Sprintf("step %d exec.jsonl payload modified after sealing", s.Index),
				})
			}
		}

		if snap, err := r.Snapshot(s.Index); err == nil && snap.RootHash != "" {
			if s.FSRoot != snap.RootHash {
				report.Valid = false
				if report.FirstTampered == -1 {
					report.FirstTampered = s.Index
				}
				report.Findings = append(report.Findings, types.TamperFinding{
					StepIndex: s.Index,
					Field:     "fs_root",
					Expected:  s.FSRoot,
					Actual:    snap.RootHash,
					Message:   fmt.Sprintf("step %d filesystem Merkle root mismatch", s.Index),
				})
			}
		}

		expectedMerkle := ComputeStepHash(prev, s.SpanHash, s.FSRoot, s.ExecHash)
		if s.MerkleHash != expectedMerkle {
			report.Valid = false
			if report.FirstTampered == -1 {
				report.FirstTampered = s.Index
			}
			report.Findings = append(report.Findings, types.TamperFinding{
				StepIndex: s.Index,
				Field:     "merkle_hash",
				Expected:  expectedMerkle,
				Actual:    s.MerkleHash,
				Message:   fmt.Sprintf("step %d chained SHA-256 hash mismatch", s.Index),
			})
		}
		prev = s.MerkleHash
	}

	if len(steps) > 0 && meta.HeadHash != "" && prev != meta.HeadHash {
		report.Valid = false
		if report.FirstTampered == -1 {
			report.FirstTampered = steps[len(steps)-1].Index
		}
		report.Findings = append(report.Findings, types.TamperFinding{
			StepIndex: steps[len(steps)-1].Index,
			Field:     "head_hash",
			Expected:  meta.HeadHash,
			Actual:    prev,
			Message:   "bundle_meta head_hash does not match final step Merkle hash",
		})
	}

	report.DurationMS = time.Since(start).Milliseconds()
	return report, nil
}
