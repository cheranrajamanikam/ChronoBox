package bundle

import (
	"fmt"
	"testing"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

func BenchmarkMerkleStepHash(b *testing.B) {
	prev := GenesisHash("bench-bundle")
	spanH := HashBytes([]byte(`{"op":"execute_tool","tool":"pytest"}`))
	fsH := HashBytes([]byte("config.yaml:42"))
	execH := HashBytes([]byte("exit 0"))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		prev = ComputeStepHash(prev, spanH, fsH, execH)
	}
}

func BenchmarkCompareSnapshots(b *testing.B) {
	prev := types.FSManifest{StepIndex: 1, Entries: make([]types.FSEntry, 128)}
	curr := types.FSManifest{StepIndex: 2, Entries: make([]types.FSEntry, 128)}
	for i := 0; i < 128; i++ {
		h := fmt.Sprintf("%064x", i)
		p := fmt.Sprintf("src/pkg/file_%d.go", i)
		prev.Entries[i] = types.FSEntry{Path: p, Size: 512, Mode: 0o644, SHA256: h}
		if i%16 == 0 {
			h = fmt.Sprintf("%064x", i+10000)
		}
		curr.Entries[i] = types.FSEntry{Path: p, Size: 512, Mode: 0o644, SHA256: h}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = CompareSnapshots(prev, curr)
	}
}
