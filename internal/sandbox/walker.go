package sandbox

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

var defaultIgnoredDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	"__pycache__":  true,
	".venv":        true,
	".pytest_cache": true,
	"dist":         false,
}

// IgnoreMatcher evaluates .gitignore-style exclusion rules.
type IgnoreMatcher struct {
	patterns []ignorePattern
}

type ignorePattern struct {
	glob     string
	dirOnly  bool
	negated  bool
	anchored bool
}

// LoadGitignore reads <root>/.gitignore if present and returns an IgnoreMatcher.
func LoadGitignore(root string) *IgnoreMatcher {
	m := &IgnoreMatcher{}
	f, err := os.Open(filepath.Join(root, ".gitignore"))
	if err != nil {
		return m
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		p := ignorePattern{}
		if strings.HasPrefix(line, "!") {
			p.negated = true
			line = strings.TrimPrefix(line, "!")
		}
		if strings.HasSuffix(line, "/") {
			p.dirOnly = true
			line = strings.TrimSuffix(line, "/")
		}
		if strings.HasPrefix(line, "/") {
			p.anchored = true
			line = strings.TrimPrefix(line, "/")
		}
		p.glob = filepath.ToSlash(line)
		m.patterns = append(m.patterns, p)
	}
	return m
}

// Match reports whether relSlash should be ignored.
func (m *IgnoreMatcher) Match(relSlash string, isDir bool) bool {
	if m == nil {
		return false
	}
	ignored := false
	base := path.Base(relSlash)
	for _, p := range m.patterns {
		if p.dirOnly && !isDir {
			continue
		}
		target := base
		if p.anchored || strings.Contains(p.glob, "/") {
			target = relSlash
		}
		if matched, _ := path.Match(p.glob, target); matched {
			ignored = !p.negated
		} else if !p.anchored && isDir && relSlash == p.glob {
			ignored = !p.negated
		}
	}
	return ignored
}

// WalkWorkspace traverses root respecting .gitignore rules and default exclusions,
// returning deterministically sorted FSEntry records with SHA-256 content hashes.
func WalkWorkspace(root string) ([]types.FSEntry, error) {
	matcher := LoadGitignore(root)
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
		if relSlash == "." {
			return nil
		}
		if d.IsDir() {
			if defaultIgnoredDirs[d.Name()] {
				return filepath.SkipDir
			}
			if matcher.Match(relSlash, true) {
				return filepath.SkipDir
			}
			return nil
		}
		if matcher.Match(relSlash, false) {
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
		sum := sha256.Sum256(data)
		entries = append(entries, types.FSEntry{
			Path:   relSlash,
			Size:   int64(len(data)),
			Mode:   uint32(info.Mode().Perm()),
			SHA256: hex.EncodeToString(sum[:]),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Path < entries[j].Path
	})
	return entries, nil
}
