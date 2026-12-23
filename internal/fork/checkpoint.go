package fork

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cheranrajamanikam/ChronoBox/internal/bundle"
	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// MaterializeCheckpoint restores the exact recorded workspace filesystem snapshot
// at stepK from the bundle's content-addressed SHA-256 blob store into targetDir.
func MaterializeCheckpoint(r *bundle.Reader, stepK int, targetDir string) (types.FSManifest, error) {
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return types.FSManifest{}, fmt.Errorf("create checkpoint dir: %w", err)
	}
	manifest, err := r.Snapshot(stepK)
	if err != nil {
		return types.FSManifest{}, err
	}

	absTarget, err := filepath.Abs(targetDir)
	if err != nil {
		return types.FSManifest{}, err
	}

	for _, entry := range manifest.Entries {
		cleanRel := filepath.Clean(filepath.FromSlash(entry.Path))
		if strings.HasPrefix(cleanRel, "..") || filepath.IsAbs(cleanRel) {
			return manifest, fmt.Errorf("unsafe path in checkpoint manifest: %q", entry.Path)
		}
		dest := filepath.Join(absTarget, cleanRel)
		if !strings.HasPrefix(dest, absTarget+string(filepath.Separator)) && dest != absTarget {
			return manifest, fmt.Errorf("path traversal blocked: %q", entry.Path)
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return manifest, fmt.Errorf("mkdir %s: %w", filepath.Dir(dest), err)
		}
		data, err := r.GetBlob(entry.SHA256)
		if err != nil {
			return manifest, fmt.Errorf("restore %s (%s): %w", entry.Path, entry.SHA256, err)
		}
		mode := os.FileMode(entry.Mode)
		if mode == 0 {
			mode = 0o644
		}
		if err := os.WriteFile(dest, data, mode); err != nil {
			return manifest, fmt.Errorf("write %s: %w", dest, err)
		}
	}
	return manifest, nil
}
