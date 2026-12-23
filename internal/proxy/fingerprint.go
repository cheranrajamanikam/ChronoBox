package proxy

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// FingerprintRequest computes a deterministic SHA-256 digest over provider, endpoint,
// canonicalized prompt/tool body, and optional toolCallID.
func FingerprintRequest(provider, endpoint string, body []byte, toolCallID string) (string, error) {
	canon := CanonicalizeJSON(body)
	if provider == "" {
		provider = detectProvider(endpoint)
	}
	h := sha256.New()
	_, _ = h.Write([]byte(strings.ToLower(strings.TrimSpace(provider))))
	_, _ = h.Write([]byte("\n"))
	_, _ = h.Write([]byte(strings.TrimRight(strings.TrimSpace(endpoint), "/")))
	_, _ = h.Write([]byte("\n"))
	_, _ = h.Write([]byte(strings.TrimSpace(toolCallID)))
	_, _ = h.Write([]byte("\n"))
	_, _ = h.Write(canon)
	return hex.EncodeToString(h.Sum(nil)), nil
}

// FingerprintNormalized hashes an already-normalized request with an optional toolCallID.
func FingerprintNormalized(req NormalizedRequest, toolCallID string) string {
	h := sha256.New()
	_, _ = h.Write([]byte(req.Provider))
	_, _ = h.Write([]byte("\n"))
	_, _ = h.Write([]byte(req.Endpoint))
	_, _ = h.Write([]byte("\n"))
	_, _ = h.Write([]byte(strings.TrimSpace(toolCallID)))
	_, _ = h.Write([]byte("\n"))
	_, _ = h.Write(req.CanonicalBody)
	return hex.EncodeToString(h.Sum(nil))
}
