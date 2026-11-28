#!/usr/bin/env bash
# One-shot contract deployment for the local devnet stack. Deploys the full
# UMA/CTF/NegRisk stack to the compose Anvil service and exports the manifest
# (+ABIs) into the shared /out volume for the backend services.
#
# Idempotency: if a manifest already exists and its contracts still have code
# on the target chain, deployment is skipped; a stale manifest (chain reset
# with the volume surviving) forces a fresh deploy.
set -euo pipefail

RPC_URL="${RPC_URL:-http://anvil:8545}"
OUT_DIR="${OUT_DIR:-/out}"
BROADCAST=/app/contracts/broadcast/DeployDemo.s.sol/31337/run-latest.json

# Well-known Anvil development accounts; same topology as scripts/test-backend-e2e.sh.
deployer=0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266
market_admin=0x70997970C51812dc3A010C7d01b50e0d17dc79C8
uma_admin=0x3C44CdDdB6a900fa2b585dd299e03d12FA4293BC
operator=0x90F79bf6EB2c4f870365E785982E1f101E93b906
adapter_vault=0x15d34AAf54267DB7D7c367839AAf71A00a2C6A65
voter_one=0x9965507D1a55bcC2695C58ba16FB37d819B0A4dc
voter_two=0x976EA74026E726554dB657fA54763abd0C3a0aa9
voter_three=0x14dC79964da2C15b23698B31D3E2bB296D513A9F

echo "deployer: waiting for anvil at $RPC_URL"
until cast block-number --rpc-url "$RPC_URL" >/dev/null 2>&1; do
    sleep 0.5
done

existing=""
if [ -f "$OUT_DIR/deployment.json" ]; then
    existing=$(python3 - "$OUT_DIR/deployment.json" <<'PYEOF'
import json, sys
try:
    print(json.load(open(sys.argv[1]))["profiles"]["BINARY"]["ctf"])
except Exception:
    pass
PYEOF
)
fi

if [ -n "$existing" ]; then
    code=$(cast code "$existing" --rpc-url "$RPC_URL" 2>/dev/null || echo "0x")
    if [ -n "$code" ] && [ "$code" != "0x" ]; then
        echo "deployer: manifest contracts live on chain at $existing; nothing to do"
        exit 0
    fi
    echo "deployer: stale manifest (chain was reset); redeploying"
fi

echo "deployer: deploying full stack to $RPC_URL"
cd /app/contracts
forge script script/DeployDemo.s.sol \
    --sig "run(address,address,address,address,address,address,address,address)" \
    "$deployer" "$market_admin" "$uma_admin" "$operator" "$adapter_vault" \
    "$voter_one" "$voter_two" "$voter_three" \
    --rpc-url "$RPC_URL" --sender "$deployer" --unlocked --broadcast --slow

mkdir -p "$OUT_DIR"
python3 /app/scripts/export-contracts.py \
    --broadcast "$BROADCAST" \
    --rpc-url "$RPC_URL" --deployer "$deployer" --uma-admin "$uma_admin" \
    --output "$OUT_DIR"
echo "deployer: done; manifest at $OUT_DIR/deployment.json"
