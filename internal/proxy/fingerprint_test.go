package proxy

import (
	"net/http"
	"strings"
	"testing"
)

func TestCanonicalFingerprinterDeterminism(t *testing.T) {
	bodyA := []byte(`{"model":"gpt-4.1","temperature":0,"request_id":"aaa-111","messages":[{"role":"user","content":"hi"}]}`)
	bodyB := []byte(`{"messages":[{"content":"hi","role":"user"}],"request_id":"bbb-222","temperature":0,"model":"gpt-4.1"}`)

	fpA, err := FingerprintRequest("openai", "/v1/chat/completions", bodyA, "call_1")
	if err != nil {
		t.Fatal(err)
	}
	fpB, err := FingerprintRequest("openai", "/v1/chat/completions", bodyB, "call_1")
	if err != nil {
		t.Fatal(err)
	}
	if fpA != fpB {
		t.Fatalf("expected identical fingerprints despite key order & volatile fields: %s != %s", fpA, fpB)
	}

	fpC, _ := FingerprintRequest("openai", "/v1/chat/completions", bodyB, "call_2")
	if fpA == fpC {
		t.Fatalf("expected distinct fingerprints for different tool_call_id")
	}

	h := http.Header{}
	h.Set("Authorization", "Bearer sk-secret-12345")
	h.Set("X-Request-Id", "req-999")
	h.Set("Content-Type", "application/json")
	clean := NormalizeHeaders(h)
	if _, ok := clean["authorization"]; ok {
		t.Fatalf("authorization header must be stripped")
	}
	if _, ok := clean["x-request-id"]; ok {
		t.Fatalf("x-request-id header must be stripped")
	}
	if clean["content-type"] != "application/json" {
		t.Fatalf("expected content-type preserved, got %v", clean)
	}
}

func TestSecretRedaction(t *testing.T) {
	raw := "Authorization: Bearer sk-1234567890abcdef1234 and sk-ant-abcdefghijklmnopqrstuv plus AIzaSyB12345678901234567890 and ghp_123456789012345678901234"
	red := RedactString(raw)
	for _, secret := range []string{"sk-1234567890abcdef1234", "sk-ant-abcdefghijklmnopqrstuv", "AIzaSyB12345678901234567890", "ghp_123456789012345678901234"} {
		if strings.Contains(red, secret) {
			t.Fatalf("secret %q leaked in redacted string: %s", secret, red)
		}
	}
	h := http.Header{"Authorization": {"Bearer topsecret"}, "Accept": {"application/json"}}
	rh := RedactHeaders(h)
	if rh.Get("Authorization") != "[REDACTED]" {
		t.Fatalf("expected Authorization redacted, got %q", rh.Get("Authorization"))
	}
	if rh.Get("Accept") != "application/json" {
		t.Fatalf("expected Accept preserved")
	}
}
