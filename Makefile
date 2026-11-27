SHELL := /bin/bash
.DEFAULT_GOAL := check

.PHONY: install check contracts-install contracts-test contracts-abi contracts-smoke api worker web anvil db-up db-stop

install: contracts-install
	cd apps/web && pnpm install --frozen-lockfile

check: contracts-test
	cd backend && go test -race ./...
	python3 scripts/check-order-fixture.py
	cd apps/web && NEXT_TELEMETRY_DISABLED=1 pnpm build
	docker compose config --quiet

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

web:
	cd apps/web && NEXT_TELEMETRY_DISABLED=1 pnpm dev --hostname 127.0.0.1

anvil:
	anvil --host 127.0.0.1 --port "$${ANVIL_PORT:-8545}" --chain-id 31337

db-up:
	docker compose up -d --wait postgres

db-stop:
	docker compose stop postgres
