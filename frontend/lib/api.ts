import type { TraceDetail, TraceListResponse } from "./types";

const API_BASE = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

export async function listTraces(params?: {
  project?: string;
  limit?: number;
  offset?: number;
}): Promise<TraceListResponse> {
  const q = new URLSearchParams();
  if (params?.project) q.set("project", params.project);
  if (params?.limit) q.set("limit", String(params.limit));
  if (params?.offset) q.set("offset", String(params.offset));
  const res = await fetch(`${API_BASE}/v1/traces?${q.toString()}`, {
    cache: "no-store",
  });
  if (!res.ok) throw new Error(`list traces: ${res.status}`);
  return res.json();
}

export async function getTrace(id: string): Promise<TraceDetail> {
  const res = await fetch(`${API_BASE}/v1/traces/${encodeURIComponent(id)}`, {
    cache: "no-store",
  });
  if (!res.ok) throw new Error(`get trace: ${res.status}`);
  return res.json();
}
