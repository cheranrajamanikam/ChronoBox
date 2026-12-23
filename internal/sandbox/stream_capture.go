package sandbox

import (
	"bytes"
	"sync"
)

// StreamCapture is a thread-safe bounded buffer preserving raw ANSI escape sequences
// while fanning out live chunks to an optional observer callback.
type StreamCapture struct {
	mu        sync.Mutex
	buf       bytes.Buffer
	maxBytes  int
	truncated bool
	onChunk   func([]byte)
}

// NewStreamCapture creates a StreamCapture capped at maxBytes (default 4 MiB).
func NewStreamCapture(maxBytes int, onChunk func([]byte)) *StreamCapture {
	if maxBytes <= 0 {
		maxBytes = 4 << 20
	}
	return &StreamCapture{
		maxBytes: maxBytes,
		onChunk:  onChunk,
	}
}

// Write appends raw ANSI-preserved bytes to the buffer and invokes onChunk.
func (s *StreamCapture) Write(p []byte) (int, error) {
	s.mu.Lock()
	rem := s.maxBytes - s.buf.Len()
	if rem > 0 {
		if len(p) <= rem {
			_, _ = s.buf.Write(p)
		} else {
			_, _ = s.buf.Write(p[:rem])
			s.truncated = true
		}
	} else {
		s.truncated = true
	}
	cb := s.onChunk
	s.mu.Unlock()

	if cb != nil && len(p) > 0 {
		cp := make([]byte, len(p))
		copy(cp, p)
		cb(cp)
	}
	return len(p), nil
}

// String returns the captured output with ANSI escape codes intact.
func (s *StreamCapture) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.truncated {
		return s.buf.String() + "\n... [output truncated at buffer limit]\n"
	}
	return s.buf.String()
}

// Truncated reports whether output exceeded maxBytes.
func (s *StreamCapture) Truncated() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.truncated
}

// Len returns the number of buffered bytes.
func (s *StreamCapture) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Len()
}
