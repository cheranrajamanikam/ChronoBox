package proxy

import (
	"fmt"
	"testing"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

func BenchmarkCassetteExactLookup(b *testing.B) {
	entries := make([]types.CassetteEntry, 256)
	for i := range entries {
		fp, _ := FingerprintRequest("openai", "/v1/chat/completions", []byte(fmt.Sprintf(`{"step":%d}`, i)), "")
		entries[i] = types.CassetteEntry{
			ID:            fmt.Sprintf("c-%d", i),
			StepIndex:     i + 1,
			CanonicalHash: fp,
			Model:         "gpt-4.1",
			ResponseBody:  `{"ok":true}`,
		}
	}
	matcher := NewMatcher(entries, MatchExact)
	target := entries[128]
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := matcher.Match(target.StepIndex, target.CanonicalHash, "", "gpt-4.1"); err != nil {
			b.Fatal(err)
		}
	}
}
