package schema

import (
	"encoding/json"
	"time"
)

// SpanKind classifies a span so the frontend can color/shape nodes.
type SpanKind string

const (
	KindRun     SpanKind = "run"
	KindAgent   SpanKind = "agent"
	KindLLM     SpanKind = "llm"
	KindTool    SpanKind = "tool"
	KindHandoff SpanKind = "handoff"
	KindOther   SpanKind = "other"
)

// Span is the canonical, engine-agnostic unit of work.
type Span struct {
	ID               string            `json:"id"`
	TraceID          string            `json:"trace_id"`
	ParentSpanID     string            `json:"parent_span_id,omitempty"`
	Kind             SpanKind          `json:"kind"`
	Engine           string            `json:"engine,omitempty"`
	Name             string            `json:"name"`
	AgentName        string            `json:"agent_name,omitempty"`
	Model            string            `json:"model,omitempty"`
	StartTime        time.Time         `json:"start_time"`
	EndTime          time.Time         `json:"end_time,omitempty"`
	DurationMs       int64             `json:"duration_ms,omitempty"`
	Status           string            `json:"status,omitempty"`
	Error            string            `json:"error,omitempty"`
	PromptTokens     int64             `json:"prompt_tokens,omitempty"`
	CompletionTokens int64             `json:"completion_tokens,omitempty"`
	Input            json.RawMessage   `json:"input,omitempty"`
	Output           json.RawMessage   `json:"output,omitempty"`
	Tags             map[string]string `json:"tags,omitempty"`
	Metadata         map[string]any    `json:"metadata,omitempty"`
}

// Trace is one top-level orchestration run.
type Trace struct {
	ID         string    `json:"id"`
	ExternalID string    `json:"external_id,omitempty"`
	Name       string    `json:"name"`
	Engine     string    `json:"engine,omitempty"`
	Project    string    `json:"project,omitempty"`
	Status     string    `json:"status,omitempty"`
	StartedAt  time.Time `json:"started_at"`
	EndedAt    time.Time `json:"ended_at,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}
