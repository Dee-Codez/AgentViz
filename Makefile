.PHONY: db-up db-down backend frontend ingest help

db-up:
	docker compose up -d postgres

db-down:
	docker compose down

backend:
	cd backend && go run ./cmd/server

ingest:
	cd backend && go run ./cmd/ingest $(ARGS)

frontend:
	cd frontend && npm run dev

help:
	@echo "make db-up      start postgres"
	@echo "make backend    run the ingestion + API server (:8080)"
	@echo "make frontend   run the Next.js UI (:3000)"
	@echo "make ingest ARGS='examples/normalized.json'  push a trace file"
