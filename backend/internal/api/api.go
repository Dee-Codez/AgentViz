package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"agentviz/backend/internal/ingest"
	"agentviz/backend/internal/otel"
	"agentviz/backend/internal/schema"
	"agentviz/backend/internal/store"
)

type Server struct {
	store *store.Store
}

func New(s *store.Store) *Server {
	return &Server{store: s}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/traces", s.ingest)
	mux.HandleFunc("GET /v1/traces", s.listTraces)
	mux.HandleFunc("GET /v1/traces/{id}", s.getTrace)
	mux.HandleFunc("GET /healthz", s.health)
	return withCORS(mux)
}

// ingest accepts either an OTLP/HTTP export request or the friendly
// normalized format and persists the result. This is the single ingest door.
func (s *Server) ingest(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 64<<20))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if len(body) == 0 {
		writeErr(w, http.StatusBadRequest, errors.New("empty body"))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	switch {
	case otel.LooksLikeExportRequest(body):
		var req otel.ExportTraceServiceRequest
		if err := json.Unmarshal(body, &req); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		traces, spans, err := otel.ParseExportRequest(req)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		if err := s.persist(ctx, traces, spans); err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"accepted": len(traces), "spans": len(spans)})

	case ingest.LooksLikeNormalized(body):
		trace, spans, err := ingest.ParseNormalized(body)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		if err := s.persist(ctx, []schema.Trace{trace}, spans); err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"accepted": 1, "trace_id": trace.ID})

	default:
		writeErr(w, http.StatusBadRequest, errors.New("unrecognized payload: expected an OTLP export request (resourceSpans) or a normalized trace (spans)"))
	}
}

func (s *Server) persist(ctx context.Context, traces []schema.Trace, spans []schema.Span) error {
	for _, t := range traces {
		if err := s.store.InsertTrace(ctx, t); err != nil {
			return err
		}
	}
	if len(spans) > 0 {
		if err := s.store.InsertSpans(ctx, spans); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) listTraces(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	project := q.Get("project")
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	traces, total, err := s.store.ListTraces(ctx, project, limit, offset)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"traces": traces, "total": total})
}

func (s *Server) getTrace(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	trace, err := s.store.GetTrace(ctx, id)
	if err != nil {
		writeErr(w, http.StatusNotFound, errors.New("trace not found"))
		return
	}
	spans, err := s.store.GetSpans(ctx, id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"trace": trace, "spans": spans})
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ---- helpers ----

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
