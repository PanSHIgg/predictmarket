#!/usr/bin/env bash
# Regenerate Go contract bindings from the exported ABIs in .local/contracts/abi.
# Requires abigen on PATH (go install github.com/ethereum/go-ethereum/cmd/abigen@latest).
set -euo pipefail

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
abi_dir="$root/.local/contracts/abi"
out_dir="$root/backend/internal/bindings"
mkdir -p -- "$out_dir"

contracts=(
    ConditionalTokens
    NegRiskAdapter
    WrappedCollateral
    MockUSD
    BinaryMarketRegistry
    FixedEventRegistry
    MarketUmaCtfAdapter
    NegRiskEventOperator
    DemoExchange
    SmartAccountFactory
    SmartAccount
    OptimisticOracleV2
    VotingV2
    VotingToken
)

for name in "${contracts[@]}"; do
    if [[ ! -f "$abi_dir/$name.json" ]]; then
        echo "missing ABI: $abi_dir/$name.json" >&2
        exit 1
    fi
    abigen --abi "$abi_dir/$name.json" --pkg bindings --type "$name" --out "$out_dir/${name,,}.go"
done
echo "generated ${#contracts[@]} bindings in $out_dir"
