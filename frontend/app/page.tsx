"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { listTraces } from "@/lib/api";
import type { Trace } from "@/lib/types";
import { fmtDuration } from "@/lib/colors";

export default function Home() {
  const [traces, setTraces] = useState<Trace[]>([]);
  const [total, setTotal] = useState(0);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    listTraces({ limit: 100 })
      .then((res) => {
        setTraces(res.traces);
        setTotal(res.total);
      })
      .catch((e) => setError(String(e)))
      .finally(() => setLoading(false));
  }, []);

  return (
    <div className="container">
      <h1>AgentViz</h1>
      <p className="subtle">
        Framework-agnostic AI agent orchestration traces — {total} runs
      </p>

      <div className="card" style={{ marginTop: 16 }}>
        {loading && <p className="subtle">Loading…</p>}
        {error && (
          <p className="subtle">
            Failed to reach backend: {error}. Is it running on :8080?
          </p>
        )}
        {!loading && !error && traces.length === 0 && (
          <p className="subtle">
            No traces yet. Ingest one with{" "}
            <code className="mono">make ingest ARGS=examples/normalized.json</code>
          </p>
        )}
        {traces.length > 0 && (
          <table>
            <thead>
              <tr>
                <th>Name</th>
                <th>Project</th>
                <th>Engine</th>
                <th>Status</th>
                <th>Duration</th>
                <th>Started</th>
              </tr>
            </thead>
            <tbody>
              {traces.map((t) => (
                <tr key={t.id}>
                  <td>
                    <Link href={`/traces/${t.id}`}>{t.name}</Link>
                  </td>
                  <td>{t.project ?? "—"}</td>
                  <td>{t.engine ?? "—"}</td>
                  <td>
                    <span
                      className="badge"
                      style={{
                        background:
                          t.status === "error"
                            ? "#7f1d1d"
                            : t.status === "ok"
                            ? "#14532d"
                            : "#1e3a8a",
                        color: "#e5e7eb",
                      }}
                    >
                      {t.status ?? "unknown"}
                    </span>
                  </td>
                  <td>
                    {t.ended_at && t.started_at
                      ? fmtDuration(
                          new Date(t.ended_at).getTime() -
                            new Date(t.started_at).getTime()
                        )
                      : "—"}
                  </td>
                  <td>{new Date(t.started_at).toLocaleString()}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  );
}
