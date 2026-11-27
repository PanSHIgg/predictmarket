SHELL := /bin/bash
.DEFAULT_GOAL := check

.PHONY: check-wsl install check api worker web anvil db-up db-stop

check-wsl:
	@bash scripts/require-wsl.sh

install: check-wsl
	cd apps/web && pnpm install --frozen-lockfile

check: check-wsl
	cd backend && go test -race ./...
	cd contracts && forge build
	python3 scripts/check-order-fixture.py
	cd apps/web && NEXT_TELEMETRY_DISABLED=1 pnpm build
	docker compose config --quiet

api: check-wsl
	cd backend && go run ./cmd/api

worker: check-wsl
	cd backend && go run ./cmd/worker

web: check-wsl
	cd apps/web && NEXT_TELEMETRY_DISABLED=1 pnpm dev --hostname 127.0.0.1

anvil: check-wsl
	anvil --host 127.0.0.1 --port "$${ANVIL_PORT:-8545}" --chain-id 31337

db-up: check-wsl
	docker compose up -d --wait postgres

db-stop: check-wsl
	docker compose stop postgres
