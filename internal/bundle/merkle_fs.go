package bundle

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// SnapshotDelta summarizes filesystem changes between two manifests.
type SnapshotDelta struct {
	Added    []types.FSEntry `json:"added,omitempty"`
	Modified []types.FSEntry `json:"modified,omitempty"`
	Deleted  []types.FSEntry `json:"deleted,omitempty"`
}

// ComputeFSRoot deterministically computes a Merkle root hash over sorted FSEntry records.
func ComputeFSRoot(entries []types.FSEntry) string {
	if len(entries) == 0 {
		return emptySHA256()
	}
	sorted := make([]types.FSEntry, len(entries))
	copy(sorted, entries)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Path < sorted[j].Path
	})
	h := sha256.New()
	for _, e := range sorted {
		_, _ = fmt.Fprintf(h, "%s:%d:%o:%s\n", filepath.ToSlash(e.Path), e.Size, e.Mode, e.SHA256)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// CompareSnapshots computes Added, Modified, and Deleted entries between prev and curr.
func CompareSnapshots(prev, curr types.FSManifest) SnapshotDelta {
	prevMap := make(map[string]types.FSEntry, len(prev.Entries))
	for _, e := range prev.Entries {
		prevMap[filepath.ToSlash(e.Path)] = e
	}
	currMap := make(map[string]types.FSEntry, len(curr.Entries))
	for _, e := range curr.Entries {
		currMap[filepath.ToSlash(e.Path)] = e
	}

	var delta SnapshotDelta
	for p, ce := range currMap {
		pe, ok := prevMap[p]
		if !ok {
			delta.Added = append(delta.Added, ce)
			continue
		}
		if pe.SHA256 != ce.SHA256 {
			delta.Modified = append(delta.Modified, ce)
		}
	}
	for p, pe := range prevMap {
		if _, ok := currMap[p]; !ok {
			delta.Deleted = append(delta.Deleted, pe)
		}
	}
	sortEntries := func(list []types.FSEntry) {
		sort.Slice(list, func(i, j int) bool { return list[i].Path < list[j].Path })
	}
	sortEntries(delta.Added)
	sortEntries(delta.Modified)
	sortEntries(delta.Deleted)
	return delta
}

// SnapshotDirectory walks root, stores every file into cas (if non-nil), and returns a Merkle FSManifest.
func SnapshotDirectory(root string, stepIndex int, cas *BlobStore) (types.FSManifest, error) {
	var entries []types.FSEntry
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		if d.IsDir() {
			if shouldSkipDir(d.Name()) && relSlash != "." {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(relSlash, ".git/") {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		var hash string
		if cas != nil {
			hash, err = cas.Put(data)
			if err != nil {
				return err
			}
		} else {
			hash = HashBytes(data)
		}
		entries = append(entries, types.FSEntry{
			Path:   relSlash,
			Size:   int64(len(data)),
			Mode:   uint32(info.Mode().Perm()),
			SHA256: hash,
		})
		return nil
	})
	if err != nil {
		return types.FSManifest{}, fmt.Errorf("snapshot %s: %w", root, err)
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Path < entries[j].Path
	})
	return types.FSManifest{
		StepIndex: stepIndex,
		RootHash:  ComputeFSRoot(entries),
		Entries:   entries,
	}, nil
}

func shouldSkipDir(name string) bool {
	switch name {
	case ".git", "node_modules", "__pycache__", ".venv", ".next":
		return true
	}
	return false
}
