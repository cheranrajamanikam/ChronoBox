package otel

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

const (
	traceIDHexLen = 32
	spanIDHexLen  = 16
	zeroTraceID   = "00000000000000000000000000000000"
	zeroSpanID    = "0000000000000000"
)

var (
	ErrInvalidTraceParent = errors.New("invalid W3C traceparent header")
	ErrInvalidVersion     = errors.New("unsupported traceparent version")
	ErrInvalidTraceID     = errors.New("invalid trace_id: must be 32 lowercase hex chars and non-zero")
	ErrInvalidSpanID      = errors.New("invalid span_id: must be 16 lowercase hex chars and non-zero")
	ErrInvalidFlags       = errors.New("invalid trace flags: must be 2 hex chars")
)

// TraceParent represents a parsed W3C Trace Context traceparent header.
type TraceParent struct {
	Version string
	TraceID string
	SpanID  string
	Flags   string
}

// NewTraceParent creates a new sampled root W3C TraceParent with random IDs.
func NewTraceParent() (TraceParent, error) {
	tid, err := randomHex(16)
	if err != nil {
		return TraceParent{}, err
	}
	sid, err := randomHex(8)
	if err != nil {
		return TraceParent{}, err
	}
	return TraceParent{
		Version: "00",
		TraceID: tid,
		SpanID:  sid,
		Flags:   "01",
	}, nil
}

// NewChild creates a child TraceParent sharing the same TraceID and flags.
func (tp TraceParent) NewChild() (TraceParent, error) {
	sid, err := randomHex(8)
	if err != nil {
		return TraceParent{}, err
	}
	version := tp.Version
	if version == "" {
		version = "00"
	}
	flags := tp.Flags
	if flags == "" {
		flags = "01"
	}
	return TraceParent{
		Version: version,
		TraceID: strings.ToLower(tp.TraceID),
		SpanID:  sid,
		Flags:   strings.ToLower(flags),
	}, nil
}

// IsSampled reports whether the W3C sampled flag (bit 0) is set.
func (tp TraceParent) IsSampled() bool {
	b, err := hex.DecodeString(tp.Flags)
	if err != nil || len(b) != 1 {
		return false
	}
	return b[0]&0x01 == 0x01
}

// Format encodes TraceParent in canonical W3C lowercase format.
func (tp TraceParent) Format() string {
	v := tp.Version
	if v == "" {
		v = "00"
	}
	f := tp.Flags
	if f == "" {
		f = "01"
	}
	return fmt.Sprintf("%s-%s-%s-%s",
		strings.ToLower(v),
		strings.ToLower(tp.TraceID),
		strings.ToLower(tp.SpanID),
		strings.ToLower(f),
	)
}

// Validate checks W3C Trace Context Level 1 invariants.
func (tp TraceParent) Validate() error {
	v := strings.ToLower(tp.Version)
	if len(v) != 2 || !isHex(v) || v == "ff" {
		return ErrInvalidVersion
	}
	tid := strings.ToLower(tp.TraceID)
	if len(tid) != traceIDHexLen || !isHex(tid) || tid == zeroTraceID {
		return ErrInvalidTraceID
	}
	sid := strings.ToLower(tp.SpanID)
	if len(sid) != spanIDHexLen || !isHex(sid) || sid == zeroSpanID {
		return ErrInvalidSpanID
	}
	f := strings.ToLower(tp.Flags)
	if len(f) != 2 || !isHex(f) {
		return ErrInvalidFlags
	}
	return nil
}

// ParseTraceParent parses and validates a W3C traceparent header string.
func ParseTraceParent(raw string) (TraceParent, error) {
	trimmed := strings.TrimSpace(raw)
	parts := strings.Split(trimmed, "-")
	if len(parts) < 4 {
		return TraceParent{}, ErrInvalidTraceParent
	}
	// Version 00 must have strictly 4 fields.
	if parts[0] == "00" && len(parts) != 4 {
		return TraceParent{}, ErrInvalidTraceParent
	}
	tp := TraceParent{
		Version: strings.ToLower(parts[0]),
		TraceID: strings.ToLower(parts[1]),
		SpanID:  strings.ToLower(parts[2]),
		Flags:   strings.ToLower(parts[3]),
	}
	if err := tp.Validate(); err != nil {
		return TraceParent{}, err
	}
	return tp, nil
}

func isHex(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return len(s) > 0
}

func randomHex(nBytes int) (string, error) {
	buf := make([]byte, nBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
