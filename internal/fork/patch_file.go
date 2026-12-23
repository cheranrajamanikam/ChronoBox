package fork

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cheranrajamanikam/ChronoBox/internal/bundle"
	"github.com/cheranrajamanikam/ChronoBox/internal/sandbox"
	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// ApplyFilePatch applies a pre-step file edit inside workspaceDir, updates the FS manifest,
// and returns the unified FileDiff and recomputed Merkle FS root hash.
func ApplyFilePatch(workspaceDir string, manifest types.FSManifest, patch types.ForkPatch) (types.FileDiff, string, error) {
	if patch.Type != "file" {
		return types.FileDiff{}, "", fmt.Errorf("expected patch type 'file', got %q", patch.Type)
	}
	if strings.TrimSpace(patch.FilePath) == "" {
		return types.FileDiff{}, "", fmt.Errorf("file patch requires file_path")
	}

	absRoot, err := filepath.Abs(workspaceDir)
	if err != nil {
		return types.FileDiff{}, "", err
	}
	cleanRel := filepath.Clean(filepath.FromSlash(patch.FilePath))
	if strings.HasPrefix(cleanRel, "..") || filepath.IsAbs(cleanRel) {
		return types.FileDiff{}, "", fmt.Errorf("unsafe file_path %q", patch.FilePath)
	}
	dest := filepath.Join(absRoot, cleanRel)
	if !strings.HasPrefix(dest, absRoot+string(filepath.Separator)) && dest != absRoot {
		return types.FileDiff{}, "", fmt.Errorf("path traversal blocked: %q", patch.FilePath)
	}

	oldBytes, _ := os.ReadFile(dest)
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return types.FileDiff{}, "", err
	}
	newBytes := []byte(patch.FileContent)
	if err := os.WriteFile(dest, newBytes, 0o644); err != nil {
		return types.FileDiff{}, "", err
	}

	slashPath := filepath.ToSlash(cleanRel)
	diff := sandbox.ComputeLineDiff(manifest.StepIndex, slashPath, string(oldBytes), string(newBytes))
	newHash := bundle.HashBytes(newBytes)

	updated := false
	entries := make([]types.FSEntry, len(manifest.Entries))
	copy(entries, manifest.Entries)
	for i := range entries {
		if filepath.ToSlash(entries[i].Path) == slashPath {
			entries[i].Size = int64(len(newBytes))
			entries[i].SHA256 = newHash
			updated = true
			break
		}
	}
	if !updated {
		entries = append(entries, types.FSEntry{
			Path:   slashPath,
			Size:   int64(len(newBytes)),
			Mode:   0o644,
			SHA256: newHash,
		})
	}
	return diff, bundle.ComputeFSRoot(entries), nil
}
