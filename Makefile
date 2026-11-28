SHELL := /bin/bash
.DEFAULT_GOAL := check

# Prefer the gitignored machine-specific compose file when present.
COMPOSE := docker compose -f $(shell [ -f compose.local.yaml ] && echo compose.local.yaml || echo compose.yaml)

.PHONY: install check contracts-install contracts-test contracts-abi contracts-smoke api worker indexer web anvil anvil-up anvil-stop db-up db-stop stack-up stack-down bench-backend

install: contracts-install
	cd apps/web && pnpm install --frozen-lockfile

check: contracts-test
	cd backend && go test -race ./...
	python3 scripts/check-order-fixture.py
	cd apps/web && NEXT_TELEMETRY_DISABLED=1 pnpm build
	$(COMPOSE) config --quiet

contracts-install:
	bash scripts/install-contract-deps.sh

contracts-test:
	cd contracts && forge test

contracts-abi:
	cd contracts && forge build --skip test --skip script
	python3 scripts/export-contracts.py

contracts-smoke: contracts-abi
	python3 scripts/smoke-contracts.py

api:
	cd backend && go run ./cmd/api

worker:
	cd backend && go run ./cmd/worker

indexer:
	cd backend && go run ./cmd/indexer

web:
	cd apps/web && NEXT_TELEMETRY_DISABLED=1 pnpm dev --hostname 127.0.0.1

anvil:
	anvil --host 127.0.0.1 --port "$${ANVIL_PORT:-8545}" --chain-id 31337

anvil-up:
	$(COMPOSE) up -d anvil

anvil-stop:
	$(COMPOSE) stop anvil

db-up:
	$(COMPOSE) up -d --wait postgres

db-stop:
	$(COMPOSE) stop postgres

stack-up:
	$(COMPOSE) up -d --build

stack-down:
	$(COMPOSE) down

bench-backend:
	bash scripts/bench-backend.sh
