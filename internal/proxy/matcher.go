package proxy

import (
	"errors"
	"strconv"
	"sync"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// MatchPolicy controls how Replay mode matches incoming requests to recorded cassettes.
type MatchPolicy string

const (
	MatchExact        MatchPolicy = "exact"
	MatchHashFallback MatchPolicy = "hash-fallback"
	MatchFuzzyStep    MatchPolicy = "fuzzy-step"
)

// ErrCassetteMiss is returned when no recorded cassette entry matches the request.
var ErrCassetteMiss = errors.New("cassette miss: no matching recorded response")

// MatchResult describes the matched entry and which rule matched it.
type MatchResult struct {
	Entry    types.CassetteEntry `json:"entry"`
	Rule     string              `json:"rule"` // "override" | "exact" | "hash" | "step"
	Override bool                `json:"override"`
}

// Matcher matches incoming (step_idx, canonical_hash, tool_call_id) tuples against recorded cassettes.
type Matcher struct {
	mu        sync.RWMutex
	entries   []types.CassetteEntry
	policy    MatchPolicy
	overrides map[int]types.CassetteEntry
	byExact   map[string]types.CassetteEntry
	byHash    map[string][]types.CassetteEntry
	byStep    map[int]types.CassetteEntry
	used      map[string]bool
}

// NewMatcher builds a Matcher indexed for O(1) exact and hash lookups.
func NewMatcher(entries []types.CassetteEntry, policy MatchPolicy) *Matcher {
	if policy == "" {
		policy = MatchHashFallback
	}
	m := &Matcher{
		entries:   make([]types.CassetteEntry, len(entries)),
		policy:    policy,
		overrides: make(map[int]types.CassetteEntry),
		byExact:   make(map[string]types.CassetteEntry, len(entries)),
		byHash:    make(map[string][]types.CassetteEntry, len(entries)),
		byStep:    make(map[int]types.CassetteEntry, len(entries)),
		used:      make(map[string]bool),
	}
	copy(m.entries, entries)
	for _, e := range entries {
		m.byExact[exactKey(e.StepIndex, e.CanonicalHash, e.ToolCallID)] = e
		m.byHash[e.CanonicalHash] = append(m.byHash[e.CanonicalHash], e)
		if _, exists := m.byStep[e.StepIndex]; !exists {
			m.byStep[e.StepIndex] = e
		}
	}
	return m
}

// SetStepOverride registers a mocked/patched response at stepIdx (used by Time-Travel Forking).
func (m *Matcher) SetStepOverride(stepIdx int, entry types.CassetteEntry) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.overrides[stepIdx] = entry
}

// Match resolves the best recorded cassette entry under the configured MatchPolicy.
func (m *Matcher) Match(stepIdx int, canonicalHash, toolCallID, model string) (MatchResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Fork override always wins.
	if ov, ok := m.overrides[stepIdx]; ok {
		return MatchResult{Entry: ov, Rule: "override", Override: true}, nil
	}

	// 1. Exact match on (step_idx, canonical_hash, tool_call_id).
	if e, ok := m.byExact[exactKey(stepIdx, canonicalHash, toolCallID)]; ok {
		m.used[e.ID] = true
		return MatchResult{Entry: e, Rule: "exact"}, nil
	}

	if m.policy == MatchExact {
		return MatchResult{}, ErrCassetteMiss
	}

	// 2. Hash fallback ignoring step index (preferring unused entry & matching model).
	if cands := m.byHash[canonicalHash]; len(cands) > 0 {
		for _, e := range cands {
			if !m.used[e.ID] && (model == "" || e.Model == model) {
				m.used[e.ID] = true
				return MatchResult{Entry: e, Rule: "hash"}, nil
			}
		}
		m.used[cands[0].ID] = true
		return MatchResult{Entry: cands[0], Rule: "hash"}, nil
	}

	if m.policy == MatchHashFallback {
		return MatchResult{}, ErrCassetteMiss
	}

	// 3. Fuzzy step fallback matches recorded stepIdx directly.
	if e, ok := m.byStep[stepIdx]; ok {
		m.used[e.ID] = true
		return MatchResult{Entry: e, Rule: "step"}, nil
	}
	return MatchResult{}, ErrCassetteMiss
}

func exactKey(stepIdx int, hash, toolCallID string) string {
	return hash + "|" + toolCallID + "|" + strconv.Itoa(stepIdx)
}
