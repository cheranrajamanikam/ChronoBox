package proxy

import (
	"net/http"
	"regexp"
	"strings"
)

var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)Bearer\s+[A-Za-z0-9\-._~+/]+=*`),
	regexp.MustCompile(`sk-[A-Za-z0-9\-_]{16,}`),
	regexp.MustCompile(`sk-ant-[A-Za-z0-9\-_]{16,}`),
	regexp.MustCompile(`AIza[0-9A-Za-z\-_]{20,}`),
	regexp.MustCompile(`gh[pousr]_[A-Za-z0-9]{20,}`),
	regexp.MustCompile(`AKIA[0-9A-Z]{16}`),
	regexp.MustCompile(`(?i)(api[_-]?key|secret|token|password)["']?\s*[:=]\s*["']?[A-Za-z0-9\-._~+/=]{12,}`),
}

var sensitiveHeaders = map[string]bool{
	"authorization":       true,
	"proxy-authorization": true,
	"x-api-key":           true,
	"x-goog-api-key":      true,
	"cookie":              true,
	"set-cookie":          true,
}

// RedactString scrubs API keys, Bearer tokens, cloud credentials, and inline secrets.
func RedactString(s string) string {
	out := s
	for _, re := range secretPatterns {
		out = re.ReplaceAllStringFunc(out, func(match string) string {
			if strings.HasPrefix(strings.ToLower(match), "bearer ") {
				return "Bearer [REDACTED]"
			}
			if idx := strings.IndexAny(match, ":="); idx > 0 {
				return match[:idx+1] + "[REDACTED]"
			}
			return "[REDACTED_SECRET]"
		})
	}
	return out
}

// RedactBytes returns a redacted copy of raw bytes.
func RedactBytes(b []byte) []byte {
	return []byte(RedactString(string(b)))
}

// RedactHeaders returns a copy of headers with credential headers replaced by [REDACTED].
func RedactHeaders(h http.Header) http.Header {
	out := make(http.Header, len(h))
	for k, vals := range h {
		if sensitiveHeaders[strings.ToLower(k)] {
			out[k] = []string{"[REDACTED]"}
			continue
		}
		cp := make([]string, len(vals))
		for i, v := range vals {
			cp[i] = RedactString(v)
		}
		out[k] = cp
	}
	return out
}

// RedactingMiddleware wraps an HTTP handler and clones its request headers redacted before logging callbacks.
func RedactingMiddleware(next http.Handler, onHeader func(http.Header)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if onHeader != nil {
			onHeader(RedactHeaders(r.Header))
		}
		next.ServeHTTP(w, r)
	})
}
