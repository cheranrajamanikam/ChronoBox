package bundle

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
)

// ErrBlobNotFound is returned when a requested SHA-256 blob is absent.
var ErrBlobNotFound = errors.New("blob not found")

// BlobStore is a content-addressed SHA-256 store backed by SQLite blobs table
// with a bounded in-memory read cache.
type BlobStore struct {
	mu       sync.RWMutex
	db       *sql.DB
	cache    map[string][]byte
	maxCache int
}

// NewBlobStore creates a BlobStore backed by db (may be nil for pure in-memory mode).
func NewBlobStore(db *sql.DB) *BlobStore {
	return &BlobStore{
		db:       db,
		cache:    make(map[string][]byte),
		maxCache: 2048,
	}
}

// HashBytes computes the lowercase hex SHA-256 digest of content.
func HashBytes(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

// Put stores content addressed by its SHA-256 hex digest and returns the digest.
func (s *BlobStore) Put(content []byte) (string, error) {
	hash := HashBytes(content)
	cp := make([]byte, len(content))
	copy(cp, content)

	if s.db != nil {
		if _, err := s.db.Exec(
			`INSERT OR IGNORE INTO blobs (sha256, size, content) VALUES (?, ?, ?)`,
			hash, len(cp), cp,
		); err != nil {
			return "", fmt.Errorf("put blob %s: %w", hash, err)
		}
	}

	s.mu.Lock()
	if len(s.cache) >= s.maxCache {
		// Evict one arbitrary entry to keep memory bounded.
		for k := range s.cache {
			delete(s.cache, k)
			break
		}
	}
	s.cache[hash] = cp
	s.mu.Unlock()
	return hash, nil
}

// Get retrieves the bytes stored under hash.
func (s *BlobStore) Get(hash string) ([]byte, error) {
	s.mu.RLock()
	if data, ok := s.cache[hash]; ok {
		cp := make([]byte, len(data))
		copy(cp, data)
		s.mu.RUnlock()
		return cp, nil
	}
	s.mu.RUnlock()

	if s.db == nil {
		return nil, fmt.Errorf("%w: %s", ErrBlobNotFound, hash)
	}

	var data []byte
	err := s.db.QueryRow(`SELECT content FROM blobs WHERE sha256 = ?`, hash).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: %s", ErrBlobNotFound, hash)
	}
	if err != nil {
		return nil, fmt.Errorf("get blob %s: %w", hash, err)
	}

	// Verify content integrity on read.
	if HashBytes(data) != hash {
		return nil, fmt.Errorf("blob %s failed SHA-256 integrity check", hash)
	}

	s.mu.Lock()
	if len(s.cache) < s.maxCache {
		cp := make([]byte, len(data))
		copy(cp, data)
		s.cache[hash] = cp
	}
	s.mu.Unlock()
	return data, nil
}

// Has reports whether a blob with the given SHA-256 hash exists.
func (s *BlobStore) Has(hash string) bool {
	s.mu.RLock()
	if _, ok := s.cache[hash]; ok {
		s.mu.RUnlock()
		return true
	}
	s.mu.RUnlock()
	if s.db == nil {
		return false
	}
	var exists int
	err := s.db.QueryRow(`SELECT 1 FROM blobs WHERE sha256 = ? LIMIT 1`, hash).Scan(&exists)
	return err == nil && exists == 1
}

// Count returns the total number of distinct blobs stored.
func (s *BlobStore) Count() (int, error) {
	if s.db == nil {
		s.mu.RLock()
		defer s.mu.RUnlock()
		return len(s.cache), nil
	}
	var n int
	err := s.db.QueryRow(`SELECT COUNT(1) FROM blobs`).Scan(&n)
	return n, err
}
