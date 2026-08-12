-- Canonical schema (the server also applies this on startup).
CREATE TABLE IF NOT EXISTS traces (
    id          TEXT PRIMARY KEY,
    external_id TEXT,
    name        TEXT NOT NULL,
    engine      TEXT,
    project     TEXT,
    status      TEXT,
    started_at  TIMESTAMPTZ NOT NULL,
    ended_at    TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS spans (
    span_id           TEXT NOT NULL,
    trace_id          TEXT NOT NULL REFERENCES traces(id) ON DELETE CASCADE,
    parent_span_id    TEXT,
    kind              TEXT,
    engine            TEXT,
    name              TEXT,
    agent_name        TEXT,
    model             TEXT,
    started_at        TIMESTAMPTZ NOT NULL,
    ended_at          TIMESTAMPTZ,
    duration_ms       BIGINT,
    status            TEXT,
    error             TEXT,
    prompt_tokens     BIGINT,
    completion_tokens BIGINT,
    input             JSONB,
    output            JSONB,
    tags              JSONB,
    metadata          JSONB,
    PRIMARY KEY (span_id, trace_id)
);

CREATE INDEX IF NOT EXISTS idx_spans_trace ON spans (trace_id, started_at);
CREATE INDEX IF NOT EXISTS idx_traces_created ON traces (created_at DESC);
