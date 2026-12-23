package bundles

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/cheranrajamanikam/ChronoBox/internal/bundle"
)

//go:embed data/*.cbox
var embeddedFS embed.FS

// EmbeddedIDs returns the sorted list of all 10 embedded .cbox crash bundle IDs.
func EmbeddedIDs() []string {
	entries, err := fs.ReadDir(embeddedFS, "data")
	if err != nil {
		return nil
	}
	var ids []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".cbox") {
			continue
		}
		ids = append(ids, strings.TrimSuffix(e.Name(), ".cbox"))
	}
	sort.Strings(ids)
	return ids
}

// ReadEmbeddedBytes returns raw SQLite bytes for an embedded bundle ID.
func ReadEmbeddedBytes(id string) ([]byte, error) {
	return embeddedFS.ReadFile("data/" + strings.TrimSuffix(id, ".cbox") + ".cbox")
}

// MaterializeAll extracts all embedded .cbox bundles into cacheDir and returns their paths.
func MaterializeAll(cacheDir string) ([]string, error) {
	if cacheDir == "" {
		cacheDir = filepath.Join(os.TempDir(), "chronobox-embedded-bundles")
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return nil, fmt.Errorf("create embedded cache dir: %w", err)
	}
	ids := EmbeddedIDs()
	paths := make([]string, 0, len(ids))
	for _, id := range ids {
		p, err := MaterializeOne(id, cacheDir)
		if err != nil {
			return nil, err
		}
		paths = append(paths, p)
	}
	return paths, nil
}

// MaterializeOne extracts a single embedded bundle ID into cacheDir and returns its path.
func MaterializeOne(id, cacheDir string) (string, error) {
	cleanID := strings.TrimSuffix(id, ".cbox")
	raw, err := ReadEmbeddedBytes(cleanID)
	if err != nil {
		return "", fmt.Errorf("embedded bundle %q not found: %w", cleanID, err)
	}
	if cacheDir == "" {
		cacheDir = filepath.Join(os.TempDir(), "chronobox-embedded-bundles")
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return "", err
	}
	dest := filepath.Join(cacheDir, cleanID+".cbox")
	if info, err := os.Stat(dest); err == nil && info.Size() == int64(len(raw)) {
		return dest, nil
	}
	if err := os.WriteFile(dest, raw, 0o644); err != nil {
		return "", err
	}
	return dest, nil
}

// OpenEmbedded extracts (if needed) and opens an embedded bundle Reader by ID.
func OpenEmbedded(id string) (*bundle.Reader, error) {
	p, err := MaterializeOne(id, "")
	if err != nil {
		return nil, err
	}
	return bundle.Open(p)
}
