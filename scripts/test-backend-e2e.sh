#!/usr/bin/env bash
# End-to-end backend verification: fresh contracts on the worktree Anvil,
# reset PostgreSQL schema, then Go integration tests driving a real settlement
# batch, relay execution, backfill, resume, and reorg recovery.
#
# Usage: bash scripts/test-backend-e2e.sh
# Requires: docker compose services for this worktree (postgres + anvil),
# foundry on PATH or in ~/.foundry/bin, Go 1.26+.
set -euo pipefail

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
cd "$root"

export PATH="$HOME/.foundry/bin:$PATH"
if [ -f .env ]; then
    set -a; . ./.env; set +a
fi

DB_PORT="${PREDICTMARKET_DB_PORT:-55432}"
ANVIL_PORT="${PREDICTMARKET_ANVIL_PORT:-58545}"
export RPC_URL="http://127.0.0.1:${ANVIL_PORT}"
export DATABASE_URL="postgres://predictmarket:local-only@127.0.0.1:${DB_PORT}/predictmarket"
export TEST_DATABASE_URL="$DATABASE_URL"
export TEST_RPC_URL="$RPC_URL"
export DEPLOYMENT_MANIFEST="$root/.local/contracts/deployment.json"

COMPOSE="docker compose -f compose.local.yaml"

echo "==> starting postgres and anvil"
$COMPOSE up -d --wait postgres
$COMPOSE up -d anvil
sleep 1

echo "==> deploying contracts (fresh broadcast)"
deployer=0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266
market_admin=0x70997970C51812dc3A010C7d01b50e0d17dc79C8
uma_admin=0x3C44CdDdB6a900fa2b585dd299e03d12FA4293BC
operator=0x90F79bf6EB2c4f870365E785982E1f101E93b906
adapter_vault=0x15d34AAf54267DB7D7c367839AAf71A00a2C6A65
voter_one=0x9965507D1a55bcC2695C58ba16FB37d819B0A4dc
voter_two=0x976EA74026E726554dB657fA54763abd0C3a0aa9
voter_three=0x14dC79964da2C15b23698B31D3E2bB296D513A9F

export FOUNDRY_BROADCAST="$root/contracts/broadcast"
export FOUNDRY_CACHE_PATH="$root/contracts/cache"
(cd contracts && forge script script/DeployDemo.s.sol \
    --sig "run(address,address,address,address,address,address,address,address)" \
    "$deployer" "$market_admin" "$uma_admin" "$operator" "$adapter_vault" \
    "$voter_one" "$voter_two" "$voter_three" \
    --rpc-url "$RPC_URL" --sender "$deployer" --unlocked --broadcast --slow >/dev/null)
python3 scripts/export-contracts.py \
    --broadcast contracts/broadcast/DeployDemo.s.sol/31337/run-latest.json \
    --rpc-url "$RPC_URL" --deployer "$deployer" --uma-admin "$uma_admin" >/dev/null
echo "    manifest exported"

echo "==> running integration tests (they reset the schema they need)"
(cd backend && go test -count=1 -timeout 10m -v ./integration/...)
echo "==> backend e2e passed"
