package otel

import (
	"net/url"
	"sort"
	"strings"
)

// Baggage holds W3C Baggage key-value members propagated across sandbox processes.
type Baggage map[string]string

// ParseBaggage parses a W3C baggage header string into a key-value map.
// Optional member properties after ';' are stripped to retain the primary value.
func ParseBaggage(raw string) Baggage {
	bag := make(Baggage)
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return bag
	}
	for _, member := range strings.Split(raw, ",") {
		member = strings.TrimSpace(member)
		if member == "" {
			continue
		}
		// Strip optional ";prop=val" metadata.
		if semi := strings.IndexByte(member, ';'); semi >= 0 {
			member = member[:semi]
		}
		eq := strings.IndexByte(member, '=')
		if eq <= 0 {
			continue
		}
		k := strings.TrimSpace(member[:eq])
		v := strings.TrimSpace(member[eq+1:])
		if unescK, err := url.QueryUnescape(k); err == nil {
			k = unescK
		}
		if unescV, err := url.QueryUnescape(v); err == nil {
			v = unescV
		}
		if k != "" {
			bag[k] = v
		}
	}
	return bag
}

// Encode serializes Baggage into a deterministic, sorted W3C baggage header value.
func (b Baggage) Encode() string {
	if len(b) == 0 {
		return ""
	}
	keys := make([]string, 0, len(b))
	for k := range b {
		if strings.TrimSpace(k) != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, url.QueryEscape(k)+"="+url.QueryEscape(b[k]))
	}
	return strings.Join(parts, ",")
}

// InjectSandboxEnv returns a copy of baseEnv with TRACEPARENT and BAGGAGE set.
// Existing keys are deduplicated case-insensitively to remain safe on Windows.
func InjectSandboxEnv(baseEnv []string, tp TraceParent, bag Baggage) []string {
	out := make([]string, 0, len(baseEnv)+2)
	for _, kv := range baseEnv {
		eq := strings.IndexByte(kv, '=')
		if eq <= 0 {
			continue
		}
		keyUpper := strings.ToUpper(kv[:eq])
		if keyUpper == EnvTraceParent || keyUpper == EnvBaggage {
			continue
		}
		out = append(out, kv)
	}
	if err := tp.Validate(); err == nil {
		out = append(out, EnvTraceParent+"="+tp.Format())
	}
	if encoded := bag.Encode(); encoded != "" {
		out = append(out, EnvBaggage+"="+encoded)
	}
	return out
}
