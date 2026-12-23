package otel

import (
	"strings"
	"testing"
)

func TestTraceParentLifecycle(t *testing.T) {
	tp, err := NewTraceParent()
	if err != nil {
		t.Fatalf("NewTraceParent: %v", err)
	}
	if err := tp.Validate(); err != nil {
		t.Fatalf("Validate failed: %v", err)
	}
	if !tp.IsSampled() {
		t.Fatalf("expected new traceparent to be sampled")
	}

	raw := tp.Format()
	parsed, err := ParseTraceParent(raw)
	if err != nil {
		t.Fatalf("ParseTraceParent(%q): %v", raw, err)
	}
	if parsed != tp {
		t.Fatalf("roundtrip mismatch: got %+v want %+v", parsed, tp)
	}

	child, err := tp.NewChild()
	if err != nil {
		t.Fatalf("NewChild: %v", err)
	}
	if child.TraceID != tp.TraceID {
		t.Fatalf("child traceID mismatch: got %s want %s", child.TraceID, tp.TraceID)
	}
	if child.SpanID == tp.SpanID {
		t.Fatalf("child spanID must differ from parent")
	}
}

func TestParseTraceParentValidationErrors(t *testing.T) {
	cases := []string{
		"",
		"not-a-header",
		"ff-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01",
		"00-00000000000000000000000000000000-00f067aa0ba902b7-01",
		"00-4bf92f3577b34da6a3ce929d0e0e4736-0000000000000000-01",
		"00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-zz",
		"00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01-extra",
	}
	for _, raw := range cases {
		if _, err := ParseTraceParent(raw); err == nil {
			t.Errorf("expected error for invalid traceparent %q", raw)
		}
	}
}

func TestBaggageAndSandboxEnvPropagation(t *testing.T) {
	bag := Baggage{
		"chronobox.bundle": "oom-kill-pandas-etl",
		"chronobox.step":   "42",
	}
	encoded := bag.Encode()
	decoded := ParseBaggage(encoded + ";meta=ignored")
	if decoded["chronobox.bundle"] != "oom-kill-pandas-etl" {
		t.Fatalf("unexpected bundle baggage: %v", decoded)
	}
	if decoded["chronobox.step"] != "42" {
		t.Fatalf("unexpected step baggage: %v", decoded)
	}

	tp, _ := ParseTraceParent("00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01")
	base := []string{"PATH=/usr/bin", "traceparent=old-value", "BAGGAGE=old=1", "HOME=/root"}
	env := InjectSandboxEnv(base, tp, bag)

	tpCount, bagCount := 0, 0
	for _, kv := range env {
		up := strings.ToUpper(kv)
		if strings.HasPrefix(up, "TRACEPARENT=") {
			tpCount++
			if kv != "TRACEPARENT="+tp.Format() {
				t.Fatalf("unexpected TRACEPARENT value: %s", kv)
			}
		}
		if strings.HasPrefix(up, "BAGGAGE=") {
			bagCount++
		}
	}
	if tpCount != 1 || bagCount != 1 {
		t.Fatalf("expected exactly one TRACEPARENT and BAGGAGE, got tp=%d bag=%d", tpCount, bagCount)
	}
}
