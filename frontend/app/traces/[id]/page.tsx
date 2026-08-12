"use client";

import { useEffect, useMemo, useState } from "react";
import { useParams } from "next/navigation";
import Link from "next/link";
import { getTrace } from "@/lib/api";
import type { Span, TraceDetail } from "@/lib/types";
import { fmtDuration, fmtTime } from "@/lib/colors";
import TraceGraph from "@/components/TraceGraph";
import Waterfall from "@/components/Waterfall";

export default function TracePage() {
  const { id } = useParams<{ id: string }>();
  const [data, setData] = useState<TraceDetail | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [tab, setTab] = useState<"graph" | "waterfall">("graph");
  const [selected, setSelected] = useState<string | null>(null);

  useEffect(() => {
    getTrace(id)
      .then(setData)
      .catch((e) => setError(String(e)));
  }, [id]);

  const spanMap = useMemo(() => {
    const m = new Map<string, Span>();
    data?.spans.forEach((s) => m.set(s.id, s));
    return m;
  }, [data]);

  if (error) {
    return (
      <div className="container">
        <Link href="/">← back</Link>
        <p className="subtle" style={{ marginTop: 16 }}>
          {error}
        </p>
      </div>
    );
  }

  if (!data) {
    return (
      <div className="container">
        <p className="subtle">Loading trace…</p>
      </div>
    );
  }

  const t = data.trace;
  const selectedSpan = selected ? spanMap.get(selected) : null;

  return (
    <div className="container">
      <Link href="/">← all traces</Link>
      <h1 style={{ marginTop: 8 }}>{t.name}</h1>
      <p className="subtle">
        {t.project ?? "—"} · {t.engine ?? "unknown engine"} · {data.spans.length}{" "}
        spans · {t.status ?? "unknown"}
      </p>

      <div className="tabs">
        <button
          className={tab === "graph" ? "active" : ""}
          onClick={() => setTab("graph")}
        >
          Call graph
        </button>
        <button
          className={tab === "waterfall" ? "active" : ""}
          onClick={() => setTab("waterfall")}
        >
          Waterfall timeline
        </button>
      </div>

      {tab === "graph" ? (
        <TraceGraph spans={data.spans} onSelect={setSelected} />
      ) : (
        <Waterfall spans={data.spans} onSelect={setSelected} />
      )}

      {selectedSpan && (
        <div className="card" style={{ marginTop: 16 }}>
          <h2 style={{ fontSize: "1rem", marginTop: 0 }}>{selectedSpan.name}</h2>
          <p className="subtle">
            {selectedSpan.kind} · {selectedSpan.model ?? "—"} ·{" "}
            {fmtTime(selectedSpan.start_time)} → {fmtTime(selectedSpan.end_time)}{" "}
            ({fmtDuration(selectedSpan.duration_ms)})
            {selectedSpan.prompt_tokens != null &&
              ` · ${selectedSpan.prompt_tokens} in / ${selectedSpan.completion_tokens} out tokens`}
          </p>
          {selectedSpan.error && (
            <p className="subtle" style={{ color: "#f87171" }}>
              error: {selectedSpan.error}
            </p>
          )}
          <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 12 }}>
            {selectedSpan.input != null && (
              <div>
                <div className="subtle">input</div>
                <pre className="mono">
                  {JSON.stringify(selectedSpan.input, null, 2)}
                </pre>
              </div>
            )}
            {selectedSpan.output != null && (
              <div>
                <div className="subtle">output</div>
                <pre className="mono">
                  {JSON.stringify(selectedSpan.output, null, 2)}
                </pre>
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
