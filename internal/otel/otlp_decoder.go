package otel

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// ExportTraceServiceRequest matches the OTLP/HTTP JSON trace export payload.
type ExportTraceServiceRequest struct {
	ResourceSpans []ResourceSpans `json:"resourceSpans"`
}

type ResourceSpans struct {
	Resource   Resource     `json:"resource"`
	ScopeSpans []ScopeSpans `json:"scopeSpans"`
}

type Resource struct {
	Attributes []KeyValue `json:"attributes"`
}

type ScopeSpans struct {
	Scope Scope      `json:"scope"`
	Spans []OTLPSpan `json:"spans"`
}

type Scope struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type OTLPSpan struct {
	TraceID           string      `json:"traceId"`
	SpanID            string      `json:"spanId"`
	ParentSpanID      string      `json:"parentSpanId"`
	Name              string      `json:"name"`
	Kind              any         `json:"kind"`
	StartTimeUnixNano FlexUint64  `json:"startTimeUnixNano"`
	EndTimeUnixNano   FlexUint64  `json:"endTimeUnixNano"`
	Attributes        []KeyValue  `json:"attributes"`
	Events            []OTLPEvent `json:"events"`
	Status            OTLPStatus  `json:"status"`
}

type OTLPEvent struct {
	TimeUnixNano FlexUint64 `json:"timeUnixNano"`
	Name         string     `json:"name"`
	Attributes   []KeyValue `json:"attributes"`
}

type OTLPStatus struct {
	Code    any    `json:"code"`
	Message string `json:"message"`
}

type KeyValue struct {
	Key   string   `json:"key"`
	Value AnyValue `json:"value"`
}

type AnyValue struct {
	StringValue *string     `json:"stringValue,omitempty"`
	BoolValue   *bool       `json:"boolValue,omitempty"`
	IntValue    *FlexInt64  `json:"intValue,omitempty"`
	DoubleValue *float64    `json:"doubleValue,omitempty"`
	ArrayValue  *ArrayValue `json:"arrayValue,omitempty"`
	KvlistValue *Kvlist     `json:"kvlistValue,omitempty"`
}

type ArrayValue struct {
	Values []AnyValue `json:"values"`
}

type Kvlist struct {
	Values []KeyValue `json:"values"`
}

// FlexUint64 accepts both JSON numbers and quoted decimal strings per OTLP JSON spec.
type FlexUint64 uint64

func (f *FlexUint64) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "" || s == "null" {
		*f = 0
		return nil
	}
	if strings.HasPrefix(s, "\"") {
		unquoted, err := strconv.Unquote(s)
		if err != nil {
			return err
		}
		if unquoted == "" {
			*f = 0
			return nil
		}
		v, err := strconv.ParseUint(unquoted, 10, 64)
		if err != nil {
			return err
		}
		*f = FlexUint64(v)
		return nil
	}
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return err
	}
	*f = FlexUint64(v)
	return nil
}

// FlexInt64 accepts both JSON numbers and quoted integer strings per OTLP JSON spec.
type FlexInt64 int64

func (f *FlexInt64) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "" || s == "null" {
		*f = 0
		return nil
	}
	if strings.HasPrefix(s, "\"") {
		unquoted, err := strconv.Unquote(s)
		if err != nil {
			return err
		}
		if unquoted == "" {
			*f = 0
			return nil
		}
		v, err := strconv.ParseInt(unquoted, 10, 64)
		if err != nil {
			return err
		}
		*f = FlexInt64(v)
		return nil
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return err
	}
	*f = FlexInt64(v)
	return nil
}

func (v AnyValue) ToGo() any {
	switch {
	case v.StringValue != nil:
		return *v.StringValue
	case v.BoolValue != nil:
		return *v.BoolValue
	case v.IntValue != nil:
		return int64(*v.IntValue)
	case v.DoubleValue != nil:
		return *v.DoubleValue
	case v.ArrayValue != nil:
		arr := make([]any, 0, len(v.ArrayValue.Values))
		for _, elem := range v.ArrayValue.Values {
			arr = append(arr, elem.ToGo())
		}
		return arr
	case v.KvlistValue != nil:
		m := make(map[string]any, len(v.KvlistValue.Values))
		for _, kv := range v.KvlistValue.Values {
			m[kv.Key] = kv.Value.ToGo()
		}
		return m
	default:
		return nil
	}
}

// DecodeOTLPJSON parses an OTLP/HTTP JSON trace payload into normalized ChronoBox spans.
func DecodeOTLPJSON(r io.Reader) ([]types.Span, error) {
	var req ExportTraceServiceRequest
	dec := json.NewDecoder(r)
	if err := dec.Decode(&req); err != nil {
		return nil, fmt.Errorf("decode OTLP JSON: %w", err)
	}
	var out []types.Span
	for _, rs := range req.ResourceSpans {
		resAttrs := kvSliceToMap(rs.Resource.Attributes)
		for _, ss := range rs.ScopeSpans {
			for _, os := range ss.Spans {
				attrs := make(map[string]any, len(resAttrs)+len(os.Attributes))
				for k, v := range resAttrs {
					attrs[k] = v
				}
				for _, kv := range os.Attributes {
					attrs[kv.Key] = kv.Value.ToGo()
				}
				start := time.Unix(0, int64(os.StartTimeUnixNano)).UTC()
				end := time.Unix(0, int64(os.EndTimeUnixNano)).UTC()
				durMS := 0.0
				if os.EndTimeUnixNano >= os.StartTimeUnixNano && os.StartTimeUnixNano > 0 {
					durMS = float64(os.EndTimeUnixNano-os.StartTimeUnixNano) / 1e6
				}
				events := make([]types.SpanEvent, 0, len(os.Events))
				for _, ev := range os.Events {
					events = append(events, types.SpanEvent{
						Name:       ev.Name,
						Timestamp:  time.Unix(0, int64(ev.TimeUnixNano)).UTC(),
						Attributes: kvSliceToMap(ev.Attributes),
					})
				}
				opName, _ := attrs[AttrOperationName].(string)
				stepIdx := attrInt(attrs, "chronobox.step.index")
				out = append(out, types.Span{
					TraceID:       normalizeOTLPID(os.TraceID, 16),
					SpanID:        normalizeOTLPID(os.SpanID, 8),
					ParentSpanID:  normalizeOTLPID(os.ParentSpanID, 8),
					StepIndex:     stepIdx,
					Name:          os.Name,
					OperationName: opName,
					Kind:          normalizeKind(os.Kind),
					StartTime:     start,
					EndTime:       end,
					DurationMS:    durMS,
					StatusCode:    normalizeStatusCode(os.Status.Code),
					StatusMessage: os.Status.Message,
					Attributes:    attrs,
					Events:        events,
				})
			}
		}
	}
	return out, nil
}

func kvSliceToMap(kvs []KeyValue) map[string]any {
	if len(kvs) == 0 {
		return nil
	}
	m := make(map[string]any, len(kvs))
	for _, kv := range kvs {
		m[kv.Key] = kv.Value.ToGo()
	}
	return m
}

// normalizeOTLPID handles both lowercase hex (OTLP/HTTP JSON) and base64 encodings.
func normalizeOTLPID(raw string, expectedBytes int) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	expectedHex := expectedBytes * 2
	if len(s) == expectedHex && isHex(strings.ToLower(s)) {
		return strings.ToLower(s)
	}
	if decoded, err := base64.StdEncoding.DecodeString(s); err == nil && len(decoded) == expectedBytes {
		return hex.EncodeToString(decoded)
	}
	if decoded, err := base64.RawStdEncoding.DecodeString(s); err == nil && len(decoded) == expectedBytes {
		return hex.EncodeToString(decoded)
	}
	return strings.ToLower(s)
}

func normalizeKind(k any) string {
	switch v := k.(type) {
	case string:
		if v == "" {
			return "INTERNAL"
		}
		return strings.TrimPrefix(strings.ToUpper(v), "SPAN_KIND_")
	case float64:
		switch int(v) {
		case 1:
			return "INTERNAL"
		case 2:
			return "SERVER"
		case 3:
			return "CLIENT"
		case 4:
			return "PRODUCER"
		case 5:
			return "CONSUMER"
		}
	}
	return "INTERNAL"
}

func normalizeStatusCode(c any) string {
	switch v := c.(type) {
	case string:
		s := strings.TrimPrefix(strings.ToUpper(v), "STATUS_CODE_")
		if s == "" {
			return "UNSET"
		}
		return s
	case float64:
		switch int(v) {
		case 1:
			return "OK"
		case 2:
			return "ERROR"
		}
	}
	return "UNSET"
}

func attrInt(attrs map[string]any, key string) int {
	if attrs == nil {
		return 0
	}
	switch v := attrs[key].(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		i, _ := strconv.Atoi(v)
		return i
	}
	return 0
}
