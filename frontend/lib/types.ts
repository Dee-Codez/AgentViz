export type SpanKind = "run" | "agent" | "llm" | "tool" | "handoff" | "other";

export interface Span {
  id: string;
  trace_id: string;
  parent_span_id?: string;
  kind: SpanKind;
  engine?: string;
  name: string;
  agent_name?: string;
  model?: string;
  start_time: string;
  end_time?: string;
  duration_ms?: number;
  status?: string;
  error?: string;
  prompt_tokens?: number;
  completion_tokens?: number;
  input?: unknown;
  output?: unknown;
  tags?: Record<string, string>;
  metadata?: unknown;
}

export interface Trace {
  id: string;
  external_id?: string;
  name: string;
  engine?: string;
  project?: string;
  status?: string;
  started_at: string;
  ended_at?: string;
  created_at: string;
}

export interface TraceDetail {
  trace: Trace;
  spans: Span[];
}

export interface TraceListResponse {
  traces: Trace[];
  total: number;
}
