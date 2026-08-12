"use client";

import { useMemo } from "react";
import type { Span } from "@/lib/types";
import { kindColor, KIND_LABELS, fmtDuration, fmtTime } from "@/lib/colors";

export default function Waterfall({
  spans,
  onSelect,
}: {
  spans: Span[];
  onSelect?: (id: string) => void;
}) {
  const { min, max, ticks } = useMemo(() => timeRange(spans), [spans]);
  const depth = useMemo(() => computeDepth(spans), [spans]);

  const sorted = useMemo(
    () =>
      [...spans].sort(
        (a, b) =>
          new Date(a.start_time).getTime() - new Date(b.start_time).getTime()
      ),
    [spans]
  );

  const total = Math.max(max - min, 1);
  const pct = (t: number) => ((t - min) / total) * 100;

  return (
    <div className="wf">
      <div className="wf-row wf-header">
        <div className="wf-name">span</div>
        <div className="wf-track">
          {ticks.map((t, i) => (
            <span key={i} className="wf-tick" style={{ left: `${pct(t)}%` }}>
              {fmtTime(new Date(t).toISOString())}
            </span>
          ))}
        </div>
      </div>
      {sorted.map((s) => {
        const start = new Date(s.start_time).getTime();
        const end = s.end_time ? new Date(s.end_time).getTime() : start;
        const dur = Math.max(end - start, 1);
        const color = kindColor(s.kind);
        return (
          <div
            key={s.id}
            className="wf-row"
            onClick={() => onSelect?.(s.id)}
            title={`${s.name}\n${fmtTime(s.start_time)} → ${fmtTime(s.end_time)} (${fmtDuration(s.duration_ms)})`}
          >
            <div
              className="wf-name"
              style={{ paddingLeft: 8 + (depth.get(s.id) ?? 0) * 14 }}
            >
              <span className="pill" style={{ background: color }}>
                {KIND_LABELS[s.kind]}
              </span>
              <span className="wf-label">{s.name}</span>
            </div>
            <div className="wf-track">
              <div
                className="wf-bar"
                style={{
                  left: `${pct(start)}%`,
                  width: `${(dur / total) * 100}%`,
                  background: color,
                }}
              />
            </div>
          </div>
        );
      })}
    </div>
  );
}

function timeRange(spans: Span[]) {
  const times = spans.flatMap((s) => {
    const start = new Date(s.start_time).getTime();
    const end = s.end_time ? new Date(s.end_time).getTime() : start;
    return [start, end];
  });
  const min = Math.min(...times);
  const max = Math.max(...times);
  const ticks = Array.from({ length: 5 }, (_, i) => min + ((max - min) * i) / 4);
  return { min, max, ticks };
}

function computeDepth(spans: Span[]): Map<string, number> {
  const byId = new Map(spans.map((s) => [s.id, s]));
  const depth = new Map<string, number>();
  const walk = (id: string): number => {
    const cached = depth.get(id);
    if (cached != null) return cached;
    const s = byId.get(id);
    const d = s?.parent_span_id && byId.has(s.parent_span_id)
      ? walk(s.parent_span_id) + 1
      : 0;
    depth.set(id, d);
    return d;
  };
  for (const s of spans) walk(s.id);
  return depth;
}
