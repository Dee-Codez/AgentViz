import type { SpanKind } from "./types";

export const KIND_COLORS: Record<SpanKind, string> = {
  run: "#94a3b8",
  agent: "#3b82f6",
  llm: "#10b981",
  tool: "#f59e0b",
  handoff: "#8b5cf6",
  other: "#64748b",
};

export const KIND_LABELS: Record<SpanKind, string> = {
  run: "run",
  agent: "agent",
  llm: "llm",
  tool: "tool",
  handoff: "handoff",
  other: "other",
};

export function kindColor(kind?: SpanKind): string {
  return KIND_COLORS[kind ?? "other"] ?? KIND_COLORS.other;
}

export function fmtDuration(ms?: number): string {
  if (ms == null) return "—";
  if (ms < 1000) return `${ms} ms`;
  if (ms < 60000) return `${(ms / 1000).toFixed(2)} s`;
  return `${(ms / 60000).toFixed(2)} m`;
}

export function fmtTime(iso?: string): string {
  if (!iso) return "—";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleTimeString([], { hour12: false, fractionalSecondDigits: 3 });
}
