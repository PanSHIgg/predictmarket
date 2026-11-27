# PredictMarket

Local bootstrap for a prediction market with Next.js, a Go CLOB and backend, and Foundry contracts. This baseline provides process entry points and integration fixtures, not a working exchange: the API serves liveness only, the worker is idle, and there is no trading contract deployed yet.

## Local development

On Linux, use Go 1.26.5, Node 24.18.0, pnpm 10.27.0, Foundry 1.9.0, Docker Compose, and Python 3 (for fixture verification). Make sure the tools are on your `PATH`. With nvm, run `nvm use` from the repository root.

```bash
make install     # pnpm install from the committed lockfile
make check       # Go race build/tests, Foundry ABI build, fixture signatures, Next build, Compose config
```

Run the following from the repository root as needed. The Go API, web, and Anvil commands run in the foreground; stop them with Ctrl-C.

| Command | Local role |
| --- | --- |
| `make api` | Go liveness at `http://127.0.0.1:8080/healthz` |
| `make worker` | Go worker entry point; idle until settlement is implemented |
| `make web` | Next.js development page at `http://127.0.0.1:3000` |
| `make anvil` | Local test RPC at `http://127.0.0.1:8545`, chain ID 31337 |
| `make db-up` | Compose PostgreSQL 16 on `127.0.0.1:5432`, database and user `predictmarket`, password `local-only` |
| `make db-stop` | Stop local PostgreSQL without deleting its volume |

Use `PREDICTMARKET_API_ADDR`, `ANVIL_PORT`, or `PREDICTMARKET_DB_PORT` to avoid local port conflicts. Use distinct `COMPOSE_PROJECT_NAME` values for separate checkouts. These are local development services; do not use their credentials, sample addresses, or Anvil accounts outside tests.

## Integration fixture

The [binary MINT fixture](spec/fixtures/binary-mint.json) contains two EIP-712 signed orders, a book snapshot and delta, and a settlement intent and result. A buy of 10 YES at 0.60 matches a buy of 6 NO at 0.40, leaving 4 YES shares unmatched. The addresses are test samples, not deployed contracts.

Use the fixture's `types`, `market.signingDomain`, and nested `order` to verify the typed signatures. Amounts and token IDs use decimal strings; one share and one collateral unit each have six decimals. The shared Go types are in [`backend/internal/protocol`](backend/internal/protocol), and the draft settlement ABI is generated from [`IDemoExchange.sol`](contracts/src/interfaces/IDemoExchange.sol).
