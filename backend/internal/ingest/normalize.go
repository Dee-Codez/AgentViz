package ingest

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"agentviz/backend/internal/schema"
)

// NormalizedTrace is the friendly "drop a JSON file" format. It accepts an
// array of spans directly and derives trace metadata from them.
type NormalizedTrace struct {
	ID         string          `json:"id,omitempty"`
	Name       string          `json:"name,omitempty"`
	Engine     string          `json:"engine,omitempty"`
	Project    string          `json:"project,omitempty"`
	ExternalID string          `json:"external_id,omitempty"`
	Spans      []NormalizedSpan `json:"spans"`
}

type NormalizedSpan struct {
	ID               string          `json:"id,omitempty"`
	ParentSpanID     string          `json:"parent_span_id,omitempty"`
	Kind             string          `json:"kind,omitempty"`
	Engine           string          `json:"engine,omitempty"`
	Name             string          `json:"name"`
	AgentName        string          `json:"agent_name,omitempty"`
	Model            string          `json:"model,omitempty"`
	StartTime        json.RawMessage `json:"start_time,omitempty"`
	EndTime          json.RawMessage `json:"end_time,omitempty"`
	Status           string          `json:"status,omitempty"`
	Error            string          `json:"error,omitempty"`
	PromptTokens     int64           `json:"prompt_tokens,omitempty"`
	CompletionTokens int64           `json:"completion_tokens,omitempty"`
	Input            json.RawMessage `json:"input,omitempty"`
	Output           json.RawMessage `json:"output,omitempty"`
	Tags             map[string]string `json:"tags,omitempty"`
	Metadata         map[string]any  `json:"metadata,omitempty"`
}

// LooksLikeNormalized reports whether raw JSON matches the friendly format.
func LooksLikeNormalized(raw []byte) bool {
	var probe struct {
		Spans json.RawMessage `json:"spans"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return false
	}
	return len(probe.Spans) > 0
}

// ParseNormalized converts the friendly format into a canonical trace + spans.
func ParseNormalized(raw []byte) (schema.Trace, []schema.Span, error) {
	var nt NormalizedTrace
	if err := json.Unmarshal(raw, &nt); err != nil {
		return schema.Trace{}, nil, fmt.Errorf("decode normalized trace: %w", err)
	}
	if len(nt.Spans) == 0 {
		return schema.Trace{}, nil, fmt.Errorf("no spans found")
	}

	traceID := nt.ID
	if traceID == "" {
		traceID = newHexID(16)
	}

	trace := schema.Trace{
		ID:         traceID,
		ExternalID: nt.ExternalID,
		Name:       nt.Name,
		Engine:     nt.Engine,
		Project:    nt.Project,
	}

	var spans []schema.Span
	for i, ns := range nt.Spans {
		id := ns.ID
		if id == "" {
			id = newHexID(8)
		}
		start, err := parseFlexTime(ns.StartTime)
		if err != nil {
			return schema.Trace{}, nil, fmt.Errorf("span %q start_time: %w", ns.Name, err)
		}
		end, err := parseFlexTime(ns.EndTime)
		if err != nil {
			return schema.Trace{}, nil, fmt.Errorf("span %q end_time: %w", ns.Name, err)
		}
		if start.IsZero() && !end.IsZero() {
			start = end
		}

		kind := schema.SpanKind(ns.Kind)
		if kind == "" {
			kind = schema.KindOther
		}
		engine := ns.Engine
		if engine == "" {
			engine = nt.Engine
		}

		sp := schema.Span{
			ID:               id,
			TraceID:          traceID,
			ParentSpanID:     ns.ParentSpanID,
			Kind:             kind,
			Engine:           engine,
			Name:             ns.Name,
			AgentName:        ns.AgentName,
			Model:            ns.Model,
			StartTime:        start,
			EndTime:          end,
			Status:           ns.Status,
			Error:            ns.Error,
			PromptTokens:     ns.PromptTokens,
			CompletionTokens: ns.CompletionTokens,
			Input:            ns.Input,
			Output:           ns.Output,
			Tags:             ns.Tags,
			Metadata:         ns.Metadata,
		}
		if !end.IsZero() && !start.IsZero() && end.After(start) {
			sp.DurationMs = end.Sub(start).Milliseconds()
		}
		spans = append(spans, sp)

		if trace.StartedAt.IsZero() || start.Before(trace.StartedAt) {
			trace.StartedAt = start
		}
		if !end.IsZero() && (trace.EndedAt.IsZero() || end.After(trace.EndedAt)) {
			trace.EndedAt = end
		}
		if i == 0 && trace.Name == "" {
			trace.Name = ns.Name
		}
	}
	if trace.Name == "" {
		trace.Name = traceID
	}
	trace.Status = statusOf(spans)

	return trace, spans, nil
}

func statusOf(spans []schema.Span) string {
	hasError := false
	allEnded := true
	for _, s := range spans {
		if s.Status == "error" || s.Error != "" {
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

// parseFlexTime accepts RFC3339 strings or Unix epoch numbers (seconds or
// nanoseconds) as raw JSON (string or number).
func parseFlexTime(raw json.RawMessage) (time.Time, error) {
	if len(raw) == 0 {
		return time.Time{}, nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		if s == "" {
			return time.Time{}, nil
		}
		if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
			return t, nil
		}
		return time.Time{}, fmt.Errorf("invalid time %q", s)
	}
	var n float64
	if err := json.Unmarshal(raw, &n); err == nil {
		return unixToTime(n), nil
	}
	return time.Time{}, fmt.Errorf("invalid time %s", string(raw))
}

func unixToTime(n float64) time.Time {
	if n > 1e16 {
		return time.Unix(0, int64(n))
	}
	if n > 1e11 {
		return time.Unix(0, int64(n*1e6))
	}
	return time.Unix(int64(n), 0)
}

func newHexID(size int) string {
	b := make([]byte, size)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
