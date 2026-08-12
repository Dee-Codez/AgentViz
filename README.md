# AgentViz

Framework-agnostic visualizer for AI-agent orchestration. It ingests traces from
any agent engine (LangGraph, CrewAI, AutoGen, OpenAI Agents SDK, or plain
OpenTelemetry) and renders the call graph, waterfall timeline, latencies, tokens,
and data flow — without requiring any code changes in the traced app.

## Architecture

```
engine → OTLP/HTTP  ┐
                    ├─► POST /v1/traces ─► normalize ─► Postgres ─► API ─► Next.js UI
trace.json file    ┘                        (canonical schema)
```

The core idea: every engine emits the same logical events (agent runs, LLM
calls, tool calls, handoffs), just in different shapes. The backend translates
anything it receives into one canonical `Span`/`Trace` schema, so the
visualization layer never has to know which engine produced a trace.

## Quick start

```bash
# 1. start Postgres
make db-up

# 2. start the backend (ingest + API on :8080)
make backend

# 3. start the UI (Next.js on :3000)
cd frontend && npm install && npm run dev

# 4. push some example traces
make ingest ARGS="examples/normalized.json examples/otlp.json"
```

Open http://localhost:3000.

## Ingest — two ways (both zero code changes)

1. **OTLP/HTTP** — point any OpenTelemetry exporter at `http://localhost:8080/v1/traces`.
   Accepts the OTLP protobuf-JSON encoding (`Content-Type: application/json`).
2. **Normalized JSON file** — a friendly flat format (see `examples/normalized.json`),
   posted via the CLI (`make ingest`) or `curl -X POST :8080/v1/traces -d @trace.json`.

The backend auto-detects which format a payload is and normalizes it.

### Normalized format

```json
{
  "name": "support run",
  "engine": "langgraph",
  "project": "support-bot",
  "spans": [
    { "id": "a", "name": "TriageAgent", "kind": "agent", "model": "gpt-4o",
      "start_time": "2026-08-12T10:00:00Z", "end_time": "2026-08-12T10:00:04Z" },
    { "id": "b", "parent_span_id": "a", "name": "lookup_order", "kind": "tool",
      "start_time": "2026-08-12T10:00:01Z", "end_time": "2026-08-12T10:00:03Z" }
  ]
}
```

`kind` is one of `run | agent | llm | tool | handoff | other`. Times are
RFC3339 or Unix epoch (seconds/millis/nanos).

## API

| Method | Path | Description |
|---|---|---|
| POST | `/v1/traces` | Ingest OTLP or normalized trace |
| GET | `/v1/traces` | List traces (`?project=&limit=&offset=`) |
| GET | `/v1/traces/{id}` | Trace + all its spans |
| GET | `/healthz` | Health check |

## Layout

```
backend/
  cmd/server        ingestion + API server
  cmd/ingest        CLI: POST a trace file to a running server
  internal/otel     OTLP/HTTP JSON parser → canonical schema
  internal/ingest   normalized-JSON parser → canonical schema
  internal/schema   canonical Span/Trace types
  internal/store    Postgres (pgx) persistence
  internal/api      HTTP handlers
  migrations/       reference DDL
frontend/
  app/              trace list + trace detail (graph / waterfall)
  components/       React Flow call graph + Gantt-style waterfall
  lib/              API client + shared types
examples/           sample normalized + OTLP payloads
docker-compose.yml  Postgres
```

## Roadmap

- [x] Passive ingest (OTLP + JSON file) — no code changes required
- [x] Canonical schema + Postgres storage
- [x] Trace list, call graph, waterfall timeline
- [ ] Live streaming (WebSocket) + animated execution
- [ ] Handoff / explicit edge model (beyond parent-child)
- [ ] Per-engine SDK adapters (`@trace_agent`, token/cost capture)
- [ ] Cross-run diff, loop detection, cost dashboards
