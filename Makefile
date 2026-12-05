.PHONY: local-up local-down dev-api dev-web dev-agent build test-api lint-web

local-up:
	docker compose -f deploy/local/docker-compose.yml up -d

local-down:
	docker compose -f deploy/local/docker-compose.yml down

dev-api:
	cd apps/api && go run ./cmd/api

dev-web:
	cd apps/web && npm run dev

dev-agent:
	cd apps/agent && uv run uvicorn app.main:app --reload --port 8000

build:
	cd apps/api && go build ./...
	cd apps/web && npm run build

test-api:
	cd apps/api && go test ./...

lint-web:
	cd apps/web && npm run lint
