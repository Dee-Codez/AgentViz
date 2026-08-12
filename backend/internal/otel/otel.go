package otel

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"agentviz/backend/internal/schema"
)

// The following structs model the OpenTelemetry protobuf-JSON encoding of
// ExportTraceServiceRequest, which is what an OTLP/HTTP exporter posts with
// Content-Type: application/json.

type AnyValue struct {
	StringValue *string       `json:"stringValue,omitempty"`
	BoolValue   *bool         `json:"boolValue,omitempty"`
	IntValue    *string       `json:"intValue,omitempty"`
	DoubleValue *float64      `json:"doubleValue,omitempty"`
	BytesValue  []byte        `json:"bytesValue,omitempty"`
	ArrayValue  *ArrayValue   `json:"arrayValue,omitempty"`
	KvlistValue *KeyValueList `json:"kvlistValue,omitempty"`
}

type ArrayValue struct {
	Values []AnyValue `json:"values"`
}

type KeyValueList struct {
	Values []KeyValue `json:"values"`
}

type KeyValue struct {
	Key   string   `json:"key"`
	Value AnyValue `json:"value"`
}

type Resource struct {
	Attributes []KeyValue `json:"attributes"`
}

type Scope struct {
	Name string `json:"name"`
}

type Status struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type Event struct {
	Name          string     `json:"name"`
	TimeUnixNano  string     `json:"timeUnixNano"`
	Attributes    []KeyValue `json:"attributes"`
}

type Span struct {
	TraceID           string     `json:"traceId"`
	SpanID            string     `json:"spanId"`
	ParentSpanID      string     `json:"parentSpanId"`
	Name              string     `json:"name"`
	Kind              int        `json:"kind"`
	StartTimeUnixNano string     `json:"startTimeUnixNano"`
	EndTimeUnixNano   string     `json:"endTimeUnixNano"`
	Attributes        []KeyValue `json:"attributes"`
	Events            []Event    `json:"events"`
	Status            Status     `json:"status"`
}

type ScopeSpans struct {
	Scope *Scope `json:"scope"`
	Spans []Span `json:"spans"`
}

type ResourceSpans struct {
	Resource   *Resource    `json:"resource"`
	ScopeSpans []ScopeSpans `json:"scopeSpans"`
}

type ExportTraceServiceRequest struct {
	ResourceSpans []ResourceSpans `json:"resourceSpans"`
}

// LooksLikeExportRequest reports whether raw JSON is an OTLP export request.
func LooksLikeExportRequest(raw []byte) bool {
	var probe struct {
		ResourceSpans json.RawMessage `json:"resourceSpans"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return false
	}
	return len(probe.ResourceSpans) > 0
}

// ParseExportRequest converts an OTLP export request into canonical traces
// and spans, grouped by trace id.
func ParseExportRequest(req ExportTraceServiceRequest) ([]schema.Trace, []schema.Span, error) {
	type traceAcc struct {
		trace schema.Trace
		spans []schema.Span
		root  *schema.Span
	}

	acc := map[string]*traceAcc{}

	for _, rs := range req.ResourceSpans {
		resource := map[string]string{}
		if rs.Resource != nil {
			resource = FlattenAttrs(rs.Resource.Attributes)
		}
		project := resource["service.name"]

		for _, ss := range rs.ScopeSpans {
			scopeName := ""
			if ss.Scope != nil {
				scopeName = ss.Scope.Name
			}

			for _, sp := range ss.Spans {
				traceHex, err := decodeID(sp.TraceID, 16)
				if err != nil || traceHex == "" {
					continue
				}
				spanHex, err := decodeID(sp.SpanID, 8)
				if err != nil || spanHex == "" {
					continue
				}
				parentHex, _ := decodeID(sp.ParentSpanID, 8)

				attrs := FlattenAttrs(sp.Attributes)
				start, _ := parseNanos(sp.StartTimeUnixNano)
				end, _ := parseNanos(sp.EndTimeUnixNano)

				cs := schema.Span{
					ID:           spanHex,
					TraceID:      traceHex,
					ParentSpanID: parentHex,
					Name:         sp.Name,
					StartTime:    start,
					EndTime:      end,
					Tags:         attrs,
					Metadata:     map[string]any{"events": summarizeEvents(sp.Events)},
				}
				if !end.IsZero() && !start.IsZero() && end.After(start) {
					cs.DurationMs = end.Sub(start).Milliseconds()
				}
				applyStatus(&cs, sp.Status)
				applySemanticAttrs(&cs, attrs)

				engine := scopeName
				if engine == "" {
					engine = resource["gen_ai.system"]
				}

				a := acc[traceHex]
				if a == nil {
					a = &traceAcc{
						trace: schema.Trace{
							ID:        traceHex,
							Name:      sp.Name,
							Engine:    engine,
							Project:   project,
							StartedAt: start,
						},
					}
					acc[traceHex] = a
				}
				cs.Engine = engine
				a.spans = append(a.spans, cs)

				if a.trace.StartedAt.IsZero() || start.Before(a.trace.StartedAt) {
					a.trace.StartedAt = start
				}
				if !end.IsZero() && (a.trace.EndedAt.IsZero() || end.After(a.trace.EndedAt)) {
					a.trace.EndedAt = end
				}
				if parentHex == "" {
					a.root = &cs
					a.trace.Name = sp.Name
				}
			}
		}
	}

	var traces []schema.Trace
	var spans []schema.Span
	for _, a := range acc {
		a.trace.Status = traceStatus(a.spans)
		traces = append(traces, a.trace)
		spans = append(spans, a.spans...)
	}
	return traces, spans, nil
}

func traceStatus(spans []schema.Span) string {
	hasError := false
	allEnded := true
	for _, s := range spans {
		if s.Status == "error" {
			hasError = true
		}
		if s.EndTime.IsZero() {
			allEnded = false
		}
	}
	if hasError {
		return "error"
	}
	if !allEnded {
		return "running"
	}
	return "ok"
}

func applyStatus(cs *schema.Span, st Status) {
	switch st.Code {
	case 2:
		cs.Status = "error"
		if st.Message != "" {
			cs.Error = st.Message
		}
	case 1:
		cs.Status = "ok"
	}
}

// applySemanticAttrs maps OpenTelemetry GenAI / agent semantic conventions
// onto the canonical span fields.
func applySemanticAttrs(cs *schema.Span, attrs map[string]string) {
	// model
	for _, k := range []string{"gen_ai.request.model", "gen_ai.response.model", "llm.model", "agent.model"} {
		if v := attrs[k]; v != "" {
			cs.Model = v
			break
		}
	}
	// agent name
	for _, k := range []string{"agent.name", "langgraph.node", "crew.task"} {
		if v := attrs[k]; v != "" {
			cs.AgentName = v
			break
		}
	}
	// tokens
	cs.PromptTokens = intAttr(attrs, "gen_ai.usage.input_tokens", "llm.usage.prompt_tokens", "llm.usage.input_tokens")
	cs.CompletionTokens = intAttr(attrs, "gen_ai.usage.output_tokens", "llm.usage.completion_tokens", "llm.usage.output_tokens")

	// input/output previews
	if v := attrs["llm.inputMessages"]; v != "" {
		cs.Input = json.RawMessage(v)
	} else if v := attrs["gen_ai.prompt"]; v != "" {
		cs.Input = json.RawMessage(strconv.Quote(v))
	}
	if v := attrs["llm.outputMessages"]; v != "" {
		cs.Output = json.RawMessage(v)
	} else if v := attrs["gen_ai.completion"]; v != "" {
		cs.Output = json.RawMessage(strconv.Quote(v))
	}

	// kind inference
	cs.Kind = inferKind(cs.Name, attrs)
}

func inferKind(name string, attrs map[string]string) schema.SpanKind {
	isLLM := attrs["gen_ai.operation.name"] != "" || attrs["gen_ai.system"] != "" ||
		attrs["gen_ai.request.model"] != "" || attrs["llm.model"] != ""
	isTool := attrs["tool.name"] != "" || attrs["gen_ai.tool.name"] != ""
	isAgent := attrs["agent.name"] != "" || attrs["langgraph.node"] != ""

	lower := strings.ToLower(name)

	switch {
	case isAgent || strings.Contains(lower, "agent") || strings.Contains(lower, "supervisor"):
		return schema.KindAgent
	case isTool || strings.Contains(lower, "tool"):
		return schema.KindTool
	case isLLM || strings.Contains(lower, "chat") || strings.Contains(lower, "completion") ||
		strings.Contains(lower, "openai") || strings.Contains(lower, "anthropic") ||
		strings.Contains(lower, "llm") || strings.Contains(lower, "model"):
		return schema.KindLLM
	default:
		return schema.KindOther
	}
}

// FlattenAttrs converts a list of OTel KeyValues into a flat string map,
// collapsing nested maps/arrays into compact JSON.
func FlattenAttrs(kvs []KeyValue) map[string]string {
	out := map[string]string{}
	for _, kv := range kvs {
		out[kv.Key] = AnyValueToString(kv.Value)
	}
	return out
}

func AnyValueToString(v AnyValue) string {
	switch {
	case v.StringValue != nil:
		return *v.StringValue
	case v.BoolValue != nil:
		return strconv.FormatBool(*v.BoolValue)
	case v.IntValue != nil:
		return *v.IntValue
	case v.DoubleValue != nil:
		return strconv.FormatFloat(*v.DoubleValue, 'f', -1, 64)
	case len(v.BytesValue) > 0:
		return string(v.BytesValue)
	case v.ArrayValue != nil:
		parts := make([]string, len(v.ArrayValue.Values))
		for i, e := range v.ArrayValue.Values {
			parts[i] = AnyValueToString(e)
		}
		b, _ := json.Marshal(parts)
		return string(b)
	case v.KvlistValue != nil:
		m := map[string]string{}
		for _, kv := range v.KvlistValue.Values {
			m[kv.Key] = AnyValueToString(kv.Value)
		}
		b, _ := json.Marshal(m)
		return string(b)
	default:
		return ""
	}
}

func intAttr(attrs map[string]string, keys ...string) int64 {
	for _, k := range keys {
		if v := attrs[k]; v != "" {
			if n, err := strconv.ParseInt(v, 10, 64); err == nil {
				return n
			}
		}
	}
	return 0
}

func summarizeEvents(events []Event) []map[string]any {
	out := make([]map[string]any, 0, len(events))
	for _, e := range events {
		out = append(out, map[string]any{
			"name": e.Name,
			"time": e.TimeUnixNano,
			"attrs": FlattenAttrs(e.Attributes),
		})
	}
	return out
}

// decodeID decodes an OTLP id (base64 of fixed size, or hex) into lowercase hex.
func decodeID(s string, size int) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding} {
		b, err := enc.DecodeString(s)
		if err == nil && len(b) == size {
			return hex.EncodeToString(b), nil
		}
	}
	if _, err := hex.DecodeString(s); err == nil {
		return strings.ToLower(s), nil
	}
	return "", fmt.Errorf("invalid id %q", s)
}

func parseNanos(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return time.Time{}, err
	}
	return time.Unix(0, n), nil
}
