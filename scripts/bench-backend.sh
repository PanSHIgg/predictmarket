#!/usr/bin/env bash
# Backend pipeline benchmark: settlement latency/throughput, indexer catch-up,
# and outbox database writes against the RUNNING compose dev stack.
#
# The benchmark uses the dev chain and postgres but isolates itself in a
# package-private database (predictmarket_e2e), so it never interferes with
# the dev worker/indexer state; its chain transactions are additive and
# visible to the dev indexer, which is harmless background load.
#
# Usage: bash scripts/bench-backend.sh [benchtime, default 10x]
# Requires: the compose stack up (deployer completed), Go 1.26+.
set -euo pipefail

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
cd "$root"

export TEST_DATABASE_URL="postgres://predictmarket:local-only@127.0.0.1:${PREDICTMARKET_DB_PORT:-5432}/predictmarket"
export TEST_RPC_URL="http://127.0.0.1:${PREDICTMARKET_ANVIL_PORT:-8545}"
export DEPLOYMENT_MANIFEST="$root/.local/contracts/deployment.json"

# The manifest is produced inside the deployer container's shared volume;
# refresh the host copy the harness resolves against.
if docker volume inspect predictmarket-dev_chain-manifest >/dev/null 2>&1; then
    docker run --rm -v predictmarket-dev_chain-manifest:/out alpine:3 \
        cat /out/deployment.json > "$DEPLOYMENT_MANIFEST" 2>/dev/null || true
fi
if [ ! -s "$DEPLOYMENT_MANIFEST" ]; then
    echo "missing $DEPLOYMENT_MANIFEST; is the compose stack up?" >&2
    exit 1
fi

echo "==> backend pipeline benchmark (benchtime=${1:-10x})"
cd backend
exec go test -run '^$' -bench . -benchtime="${1:-10x}" -count=1 -timeout 15m -v ./integration/
