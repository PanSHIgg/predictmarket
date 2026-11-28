# PredictMarket

[简体中文](../README.md) | **English**

## About

PredictMarket is a prediction market project inspired by [Polymarket](https://polymarket.com/). It supports binary and mutually exclusive NegRisk markets. The Go backend maintains a limit order book and streams updates over WebSocket; contracts settle trades atomically on-chain. The web app supports wallet sign-in, order placement and cancellation, position splitting and redemption, and tracking proposals, disputes, and votes through UMA Optimistic Oracle V2 and the DVM.

Trading defaults to an ERC-1271 smart account with relayer-sponsored gas. This repository is for local test chains, not real funds.

![Live Bitcoin order book and limit order form](../asset/bitcoin-order-book.png)

<details>
<summary>More screenshots: market catalog and UMA resolution</summary>

These screenshots come from local Anvil. Test wallets populated the order book through the real matching API.

![Catalog of binary and NegRisk markets](../asset/markets.png)

![UMA resolution page awaiting a proposal, with the market rules](../asset/uma-resolution.png)

</details>

## Run Locally

**Prerequisites:** Linux (WSL2 Ubuntu on Windows), Docker Compose, Foundry, Go 1.26.5, Node.js 24, and pnpm 10.

### 1. Start the database, test chain, and background services

Run from the repository root. The Compose template is copied only if a local configuration does not already exist.

```bash
make contracts-install
test -f compose.local.yaml || cp compose.yaml compose.local.yaml
docker compose -f compose.local.yaml up -d --build indexer worker
mkdir -p .local/contracts
docker compose -f compose.local.yaml cp deployer:/out/deployment.json .local/contracts/deployment.json
```

### 2. Start the API

Open another terminal at the repository root. If you changed the published Compose ports, update these connection URLs to match.

```bash
DATABASE_URL=postgres://predictmarket:local-only@127.0.0.1:5432/predictmarket \
RPC_URL=http://127.0.0.1:8545 \
DEPLOYMENT_MANIFEST="$PWD/.local/contracts/deployment.json" \
RELAYER_ADDRESS=0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266 \
make api
```

### 3. Start the web app

Once `http://127.0.0.1:8080/readyz` returns success, run the following in a new terminal:

```bash
cd apps/web
pnpm install --frozen-lockfile
NEXT_PUBLIC_ENABLE_TEST_ACCOUNTS=true pnpm dev --hostname 127.0.0.1 --port 3000
```

Open [http://127.0.0.1:3000](http://127.0.0.1:3000). On a fresh deployment, markets appear after an administrator registers them and the Indexer confirms them. For a frontend-only preview, start the web app with `NEXT_PUBLIC_API_MODE=mock`; no backend is required.

To shut down, press `Ctrl+C` in the web and API terminals, then run `docker compose -f compose.local.yaml stop` from the repository root. The database volume is retained. To keep test balances and positions, export the chain state before stopping the default in-memory Anvil instance.

More details: [Frontend configuration](../apps/web/README.md) · [Backend API](../backend/API.md) · [Technical notes (Chinese)](../docs/technical-notes.md)
