"use client";

import { useMemo } from "react";
import {
  ReactFlow,
  Background,
  Controls,
  type Node,
  type Edge,
} from "@xyflow/react";
import "@xyflow/react/dist/style.css";
import type { Span } from "@/lib/types";
import { kindColor, KIND_LABELS, fmtDuration } from "@/lib/colors";

const NODE_W = 220;
const NODE_H = 58;
const H_GAP = 90;
const V_GAP = 40;

function SpanNode({ data }: { data: { span: Span } }) {
  const s = data.span;
  const color = kindColor(s.kind);
  return (
    <div
      style={{
        width: NODE_W,
        border: `1px solid ${color}`,
        borderLeft: `4px solid ${color}`,
        borderRadius: 8,
        background: "#111827",
        color: "#e5e7eb",
        padding: "8px 10px",
        fontSize: 12,
        cursor: "pointer",
      }}
    >
      <div style={{ fontWeight: 600, whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis" }}>
        {s.name}
      </div>
      <div style={{ display: "flex", gap: 6, marginTop: 4, alignItems: "center" }}>
        <span className="pill" style={{ background: color }}>{KIND_LABELS[s.kind]}</span>
        <span className="subtle">{s.model ?? s.agent_name ?? ""}</span>
        <span style={{ marginLeft: "auto", color: "#9ca3af" }}>{fmtDuration(s.duration_ms)}</span>
      </div>
    </div>
  );
}

const nodeTypes = { span: SpanNode };

export default function TraceGraph({
  spans,
  onSelect,
}: {
  spans: Span[];
  onSelect?: (id: string) => void;
}) {
  const { nodes, edges } = useMemo(() => buildLayout(spans), [spans]);

  return (
    <div style={{ height: 520, border: "1px solid #1f2937", borderRadius: 10 }}>
      <ReactFlow
        nodes={nodes}
        edges={edges}
        nodeTypes={nodeTypes}
        fitView
        fitViewOptions={{ padding: 0.2 }}
        onNodeClick={(_, node) => onSelect?.(node.id)}
        proOptions={{ hideAttribution: true }}
      >
        <Background color="#1f2937" gap={16} />
        <Controls />
      </ReactFlow>
    </div>
  );
}

function buildLayout(spans: Span[]): { nodes: Node[]; edges: Edge[] } {
  const byId = new Map(spans.map((s) => [s.id, s]));
  const children = new Map<string, Span[]>();
  const roots: Span[] = [];

  for (const s of spans) {
    if (s.parent_span_id && byId.has(s.parent_span_id)) {
      const arr = children.get(s.parent_span_id) ?? [];
      arr.push(s);
      children.set(s.parent_span_id, arr);
    } else {
      roots.push(s);
    }
  }

  const byStart = (a: Span, b: Span) =>
    new Date(a.start_time).getTime() - new Date(b.start_time).getTime();
  roots.sort(byStart);
  for (const arr of children.values()) arr.sort(byStart);

  const nodes: Node[] = [];
  const edges: Edge[] = [];
  const depthCount: Record<number, number> = {};

  const visit = (span: Span, depth: number) => {
    const idx = depthCount[depth] ?? 0;
    depthCount[depth] = idx + 1;
    nodes.push({
      id: span.id,
      type: "span",
      position: { x: depth * (NODE_W + H_GAP), y: idx * (NODE_H + V_GAP) },
      data: { span },
    });
    for (const c of children.get(span.id) ?? []) {
      edges.push({
        id: `${span.id}->${c.id}`,
        source: span.id,
        target: c.id,
        type: "smoothstep",
        style: { stroke: "#475569", strokeWidth: 1.5 },
        animated: true,
      });
      visit(c, depth + 1);
    }
  };

  for (const r of roots) visit(r, 0);
  return { nodes, edges };
}
