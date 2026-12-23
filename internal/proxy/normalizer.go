package proxy

import (
	"bytes"
	"encoding/json"
	"net/http"
	"sort"
	"strings"
)

// volatileHeaders are stripped before fingerprinting or cassette storage.
var volatileHeaders = map[string]bool{
	"authorization":       true,
	"x-api-key":           true,
	"x-goog-api-key":      true,
	"x-request-id":        true,
	"x-openai-request-id": true,
	"x-amzn-trace-id":     true,
	"traceparent":         true,
	"tracestate":          true,
	"baggage":             true,
	"date":                true,
	"user-agent":          true,
	"content-length":      true,
	"connection":          true,
	"accept-encoding":     true,
	"cf-ray":              true,
	"cookie":              true,
}

// volatileJSONFields are ignored during canonical request normalization.
var volatileJSONFields = map[string]bool{
	"request_id":       true,
	"idempotency_key":  true,
	"client_timestamp": true,
	"stream_options":   true,
	"user":             true,
}

// NormalizedRequest holds a deterministic, header-cleaned representation of an LLM/MCP call.
type NormalizedRequest struct {
	Provider      string            `json:"provider"`
	Method        string            `json:"method"`
	Endpoint      string            `json:"endpoint"`
	Headers       map[string]string `json:"headers"`
	CanonicalBody []byte            `json:"canonical_body"`
	Model         string            `json:"model,omitempty"`
}

// NormalizeHeaders strips volatile/auth headers and returns lowercase-keyed deterministic map.
func NormalizeHeaders(h http.Header) map[string]string {
	out := make(map[string]string)
	for k, vals := range h {
		lk := strings.ToLower(strings.TrimSpace(k))
		if volatileHeaders[lk] || len(vals) == 0 {
			continue
		}
		out[lk] = strings.TrimSpace(strings.Join(vals, ","))
	}
	return out
}

// CanonicalizeJSON parses JSON, drops volatile keys, sorts object keys, and emits compact JSON.
// If body is not valid JSON, returns trimmed raw bytes unchanged.
func CanonicalizeJSON(body []byte) []byte {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return nil
	}
	var v any
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return trimmed
	}
	cleaned := stripVolatile(v)
	buf := &bytes.Buffer{}
	encodeCanonical(buf, cleaned)
	return buf.Bytes()
}

// NormalizeRequest builds a canonical representation suitable for SHA-256 fingerprinting.
func NormalizeRequest(provider, method, endpoint string, h http.Header, body []byte) NormalizedRequest {
	canon := CanonicalizeJSON(body)
	model := ""
	if len(canon) > 0 {
		var m map[string]any
		if err := json.Unmarshal(canon, &m); err == nil {
			if mv, ok := m["model"].(string); ok {
				model = mv
			}
		}
	}
	if provider == "" {
		provider = detectProvider(endpoint)
	}
	return NormalizedRequest{
		Provider:      strings.ToLower(provider),
		Method:        strings.ToUpper(method),
		Endpoint:      strings.TrimRight(endpoint, "/"),
		Headers:       NormalizeHeaders(h),
		CanonicalBody: canon,
		Model:         model,
	}
}

func detectProvider(endpoint string) string {
	ep := strings.ToLower(endpoint)
	switch {
	case strings.Contains(ep, "anthropic") || strings.Contains(ep, "/v1/messages"):
		return "anthropic"
	case strings.Contains(ep, "generativelanguage") || strings.Contains(ep, "gemini"):
		return "gemini"
	case strings.Contains(ep, "mcp"):
		return "mcp"
	default:
		return "openai"
	}
}

func stripVolatile(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			if volatileJSONFields[strings.ToLower(k)] {
				continue
			}
			out[k] = stripVolatile(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, elem := range t {
			out[i] = stripVolatile(elem)
		}
		return out
	default:
		return v
	}
}

func encodeCanonical(buf *bytes.Buffer, v any) {
	switch t := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		buf.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				buf.WriteByte(',')
			}
			kb, _ := json.Marshal(k)
			buf.Write(kb)
			buf.WriteByte(':')
			encodeCanonical(buf, t[k])
		}
		buf.WriteByte('}')
	case []any:
		buf.WriteByte('[')
		for i, elem := range t {
			if i > 0 {
				buf.WriteByte(',')
			}
			encodeCanonical(buf, elem)
		}
		buf.WriteByte(']')
	case json.Number:
		buf.WriteString(t.String())
	default:
		b, _ := json.Marshal(t)
		buf.Write(b)
	}
}
