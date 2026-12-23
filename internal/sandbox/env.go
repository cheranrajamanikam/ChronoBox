package sandbox

import (
	"os"
	"strings"

	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
)

// BuildProcessEnv merges baseEnv, spec.Env, and W3C TRACEPARENT/BAGGAGE variables
// with case-insensitive deduplication so child processes bind directly to parent spans.
func BuildProcessEnv(spec RunSpec, baseEnv []string) []string {
	if baseEnv == nil {
		baseEnv = os.Environ()
	}
	merged := mergeEnv(baseEnv, spec.Env)
	bag := make(otel.Baggage)
	for k, v := range spec.Baggage {
		bag[k] = v
	}
	if spec.StepIndex > 0 {
		bag["chronobox.step"] = itoa(spec.StepIndex)
	}
	return otel.InjectSandboxEnv(merged, spec.TraceParent, bag)
}

func mergeEnv(base, overlay []string) []string {
	index := make(map[string]int, len(base)+len(overlay))
	out := make([]string, 0, len(base)+len(overlay))
	for _, list := range [][]string{base, overlay} {
		for _, kv := range list {
			eq := strings.IndexByte(kv, '=')
			if eq <= 0 {
				continue
			}
			key := strings.ToUpper(kv[:eq])
			if pos, exists := index[key]; exists {
				out[pos] = kv
			} else {
				index[key] = len(out)
				out = append(out, kv)
			}
		}
	}
	return out
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
