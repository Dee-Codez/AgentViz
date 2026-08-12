package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"agentviz/backend/internal/schema"
)

const ddl = `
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
`

type Store struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, err
	}
	if _, err := pool.Exec(ctx, ddl); err != nil {
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

func (s *Store) InsertTrace(ctx context.Context, t schema.Trace) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO traces (id, external_id, name, engine, project, status, started_at, ended_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		ON CONFLICT (id) DO UPDATE SET
			external_id = EXCLUDED.external_id,
			name = EXCLUDED.name,
			engine = EXCLUDED.engine,
			project = EXCLUDED.project,
			status = EXCLUDED.status,
			ended_at = COALESCE(EXCLUDED.ended_at, traces.ended_at)
	`, t.ID, nullStr(t.ExternalID), t.Name, nullStr(t.Engine), nullStr(t.Project),
		nullStr(t.Status), t.StartedAt, nullTime(t.EndedAt))
	return err
}

func (s *Store) InsertSpans(ctx context.Context, spans []schema.Span) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, sp := range spans {
		_, err := tx.Exec(ctx, `
			INSERT INTO spans
				(span_id, trace_id, parent_span_id, kind, engine, name, agent_name, model,
				 started_at, ended_at, duration_ms, status, error,
				 prompt_tokens, completion_tokens, input, output, tags, metadata)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)
			ON CONFLICT (span_id, trace_id) DO UPDATE SET
				parent_span_id = EXCLUDED.parent_span_id,
				kind = EXCLUDED.kind,
				ended_at = COALESCE(EXCLUDED.ended_at, spans.ended_at),
				duration_ms = EXCLUDED.duration_ms,
				status = EXCLUDED.status,
				error = EXCLUDED.error,
				output = COALESCE(EXCLUDED.output, spans.output)
		`,
			sp.ID, sp.TraceID, nullStr(sp.ParentSpanID), string(sp.Kind), nullStr(sp.Engine),
			sp.Name, nullStr(sp.AgentName), nullStr(sp.Model),
			sp.StartTime, nullTime(sp.EndTime), sp.DurationMs, nullStr(sp.Status), nullStr(sp.Error),
			sp.PromptTokens, sp.CompletionTokens,
			jsonRaw(sp.Input), jsonRaw(sp.Output),
			jsonMap(sp.Tags), jsonAny(sp.Metadata))
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) ListTraces(ctx context.Context, project string, limit, offset int) ([]schema.Trace, int, error) {
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	var total int
	err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM traces WHERE ($1 = '' OR project = $1)
	`, project).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := s.pool.Query(ctx, `
		SELECT id, external_id, name, engine, project, status, started_at, ended_at, created_at
		FROM traces
		WHERE ($1 = '' OR project = $1)
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, project, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []schema.Trace
	for rows.Next() {
		var t schema.Trace
		var externalID, engine, project_, status *string
		var endedAt *time.Time
		if err := rows.Scan(&t.ID, &externalID, &t.Name, &engine, &project_, &status,
			&t.StartedAt, &endedAt, &t.CreatedAt); err != nil {
			return nil, 0, err
		}
		t.ExternalID = deref(externalID)
		t.Engine = deref(engine)
		t.Project = deref(project_)
		t.Status = deref(status)
		if endedAt != nil { t.EndedAt = *endedAt }
		out = append(out, t)
	}
	return out, total, rows.Err()
}

func (s *Store) GetTrace(ctx context.Context, id string) (schema.Trace, error) {
	var t schema.Trace
	var externalID, engine, project_, status *string
	var endedAt *time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT id, external_id, name, engine, project, status, started_at, ended_at, created_at
		FROM traces WHERE id = $1
	`, id).Scan(&t.ID, &externalID, &t.Name, &engine, &project_, &status,
		&t.StartedAt, &endedAt, &t.CreatedAt)
	if err != nil {
		return t, err
	}
	t.ExternalID = deref(externalID)
	t.Engine = deref(engine)
	t.Project = deref(project_)
	t.Status = deref(status)
	if endedAt != nil {
		t.EndedAt = *endedAt
	}
	return t, nil
}

func (s *Store) GetSpans(ctx context.Context, traceID string) ([]schema.Span, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT span_id, parent_span_id, kind, engine, name, agent_name, model,
		       started_at, ended_at, duration_ms, status, error,
		       prompt_tokens, completion_tokens, input, output, tags, metadata
		FROM spans WHERE trace_id = $1
		ORDER BY started_at ASC
	`, traceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []schema.Span
	for rows.Next() {
		var sp schema.Span
		var parentSpanID, kind, engine, agentName, model, status, errMsg *string
		var endedAt *time.Time
		var input, output, tags, metadata []byte
		if err := rows.Scan(&sp.ID, &parentSpanID, &kind, &engine, &sp.Name, &agentName,
			&model, &sp.StartTime, &endedAt, &sp.DurationMs, &status, &errMsg,
			&sp.PromptTokens, &sp.CompletionTokens, &input, &output, &tags, &metadata); err != nil {
			return nil, err
		}
		sp.TraceID = traceID
		sp.ParentSpanID = deref(parentSpanID)
		sp.Kind = schema.SpanKind(deref(kind))
		sp.Engine = deref(engine)
		sp.AgentName = deref(agentName)
		sp.Model = deref(model)
		sp.Status = deref(status)
		sp.Error = deref(errMsg)
		if endedAt != nil { sp.EndTime = *endedAt }
		sp.Input = fromJSONB(input)
		sp.Output = fromJSONB(output)
		if len(tags) > 0 {
			_ = json.Unmarshal(tags, &sp.Tags)
		}
		if len(metadata) > 0 {
			_ = json.Unmarshal(metadata, &sp.Metadata)
		}
		out = append(out, sp)
	}
	return out, rows.Err()
}

// ---- helpers ----

func nullStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func nullTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func jsonRaw(b []byte) []byte {
	if len(b) == 0 {
		return nil
	}
	return b
}

func jsonMap(m map[string]string) []byte {
	if len(m) == 0 {
		return nil
	}
	b, _ := json.Marshal(m)
	return b
}

func jsonAny(v any) []byte {
	if v == nil {
		return nil
	}
	b, _ := json.Marshal(v)
	return b
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func fromJSONB(b []byte) json.RawMessage {
	if len(b) == 0 {
		return nil
	}
	return json.RawMessage(b)
}
