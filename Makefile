SHELL := /bin/bash
.DEFAULT_GOAL := check

.PHONY: install check api worker web anvil db-up db-stop

install:
	cd apps/web && pnpm install --frozen-lockfile

check:
	cd backend && go test -race ./...
	cd contracts && forge build
	python3 scripts/check-order-fixture.py
	cd apps/web && NEXT_TELEMETRY_DISABLED=1 pnpm build
	docker compose config --quiet

api:
	cd backend && go run ./cmd/api

worker:
	cd backend && go run ./cmd/worker

web:
	cd apps/web && NEXT_TELEMETRY_DISABLED=1 pnpm dev --hostname 127.0.0.1

anvil:
	anvil --host 127.0.0.1 --port "$${ANVIL_PORT:-8545}" --chain-id 31337

db-up:
	docker compose up -d --wait postgres

db-stop:
	docker compose stop postgres
