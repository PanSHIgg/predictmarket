# Backend API v1

Run the API, Indexer and Worker against the same **local test** PostgreSQL database,
RPC and deployment manifest. Give each worktree its own database and Anvil node.
From `backend/`, run `go run ./cmd/api` with `DATABASE_URL`, `RPC_URL` and an
absolute `DEPLOYMENT_MANIFEST`. The API applies migrations at startup. `GET
/healthz` checks liveness; `GET /readyz` needs both the writer and a confirmed
indexed block. The Worker can start separately; its absence leaves matched
orders pending, not confirmed.

`PREDICTMARKET_API_ADDR` defaults to `127.0.0.1:8080`.
`PREDICTMARKET_WEB_ORIGIN` defaults to `http://127.0.0.1:3000` and must be the
exact origin of the browser app. Send credentials on HTTP requests. In hosted
environments keep the UI and API same-site over HTTPS, set the HTTPS origin,
and rate-limit public traffic and login challenges at the proxy. The SIWE
challenge is single-use for five minutes; the 12-hour session cookie is
HttpOnly and HTTPS deployments use Secure cookies.

## HTTP

| Endpoint | Behavior |
| --- | --- |
| `GET /v1/chain` | Chain ID, confirmed block number/hash, API view time and MockUSD, OO V2 and DVM addresses for local wallet actions. |
| `GET /v1/events`, `GET /v1/events/{eventId}` | Confirmed catalog and resolution view. List accepts `kind`, `status`, `limit` and `cursor`; returns `events` and optional `nextCursor`. |
| `GET /v1/markets/{marketId}` | Child market, contracts, fee, YES/NO token IDs, close time, EIP-712 domain and resolution. |
| `GET /v1/books/{conditionId}` | Full YES-coordinate snapshot with `bookSeq`, `bids` high-to-low and `asks` low-to-high. |
| `POST /v1/auth/challenge` | `{wallet, chainId}` -> `{message, nonce, expiresAt}`. Sign the exact message with `personal_sign`. |
| `POST /v1/auth/session` | `{message, signature}` -> `{wallet, expiresAt}` and session cookie. `GET` restores the session; `DELETE` revokes it. |
| `POST /v1/orders` | `{marketId, timeInForce: "GTC", order, signature}`. Returns `{orderHash, status, matchedShares, queuedShares}`. New orders are `201`; identical retries are `200`. |
| `GET /v1/orders/{orderHash}`, `DELETE /v1/orders/{orderHash}` | Own orders only. Cancel returns `{pendingShares}` and does not cancel in-flight settlement. |
| `GET /v1/me/orders`, `GET /v1/me/fills` | Arrays, optional `limit` and `cursor`; follow `X-Next-Cursor`. Orders: `marketId`, `open=true`. Fills: `orderHash`. |
| `GET /v1/me/positions`, `GET /v1/me/wallet` | Separate EOA and Factory account positions. Wallet includes deterministic address, deployment state, live relay nonce and signing domain. |
| `POST /v1/relay/deploy` | Empty body or `{}`. Enqueue the session owner's Factory account deployment and return `requestId`. |
| `POST /v1/relay/transactions` | `{account, target, data, nonce, deadline, relayer, signature}`. The signed `WalletCall` uses `keccak256(data)` as `dataHash`. |
| `GET /v1/relay/transactions/{requestId}` | Owner-only status and known transaction hash/failure reason. Enqueue returns `202`, reuse `200`. |

Amounts, token IDs, shares, sequence numbers and revisions are decimal strings;
ticks are 1 through 99. Timestamps are RFC 3339, except signed deadlines, which
are decimal Unix seconds. Application IDs (`e-b-...`, `e-n-...`, `m-...`) are
not CTF condition IDs. A registration becomes visible at `CONFIRMATION_DEPTH`
(default 2). NegRisk markets retain their on-chain option indices; the catalog
only exposes options registered on the exchange. Resolution uses confirmed
CTF payouts, including split payouts (no single `winningOutcome`), not an
unconfirmed oracle proposal. A reported NegRisk option may be
`AWAITING_FINALIZATION` before the event's CTF payouts are written.

Order signatures use the market's domain (`PredictMarket CTF Exchange`, version
`2`); login is not trading authorization. The API checks EOA or ERC-1271 ownership,
limits, confirmed/live balances and approvals, then reserves funds atomically
across the maker's orders. Errors on API routes include `code`, `message` and
`requestId`. Trade status is not a chain receipt. Fills start at `MATCHED`, and
final fees come from canonical `OrderFill` logs. On a terminal failure, still
valid orders can recover their FIFO position; if all orders still validate, the
API closes the taker to avoid resubmitting the same failing match.

Sponsorship is off unless `RELAYER_ADDRESS` matches the Worker's signer and the
relayer is funded. The API never reads a signer key. Admission checks the
Factory policy, live nonce, per-owner and global rate limits, and estimated
gas headroom; the Worker still simulates and checks gas before broadcast.

## WebSocket

Connect to `GET /v1/ws` at the same allowed origin. Public subscribers send
`{"op":"subscribe","topic":"book","conditionId":"0x..."}`; authenticated
subscribers can also send `{"op":"subscribe","topic":"user"}`. Unsubscribe with
the same fields and `op:"unsubscribe"`. An acknowledgement has
`kind:"subscribed"` and `subscription:"book"` or `"user"`; it has no `topic`.
Protocol errors have `kind:"error"` and a `code`.

- Book frames have `topic:"book"`, `kind:"book.delta"`, `conditionId`, `bookSeq`
  and `changes` (each with `side:"BID"` or `"ASK"`, `tick`, `shares`). Zero shares
  remove the level. After subscribing, buffer frames while fetching the REST
  snapshot; discard old revisions and require continuous `bookSeq` thereafter.
- Private frames have `topic:"user"`, `kind:"order.updated"` or `"fill.updated"`,
  `revision` and the corresponding `order` or `fill` object. The cookie chooses
  the wallet; no subscription accepts a wallet argument. Reconnect, subscribe,
  then reload the REST lists and merge by entity revision.
- Both streams publish only after commit. The server disconnects slow clients;
  reconnect and refetch after a disconnect or gap. There is no replay endpoint.

## Development Boundary

The API runs a single writer per database with command-log replay on restart.
There is no public market creation, operator, or payout write endpoint. A fork
that removes a receipt **after** the configured finality depth is outside the
current Worker/API terminal recovery model. Use disposable local services and
never send live funds.

To add a market, the configured market admin calls
`BinaryMarketRegistry.createMarket` or `FixedEventRegistry.createEvent`, then
calls `registerMarket` on that profile's exchange for each question. The Indexer
publishes the confirmed registrations automatically. The frontend has no public
market setup page or creation endpoint, and the API does not hold an admin signer.

The web app defaults to this sponsored smart account for funding and settlement.
Local test collateral can be transferred to the deterministic account before
deployment. The allowlist does not include oracle methods or arbitrary transfers;
the app never substitutes an EOA transaction when sponsorship fails.

Run the API integration test with an isolated PostgreSQL and an Anvil with the
project's contracts deployed:

```sh
cd backend
TEST_DATABASE_URL="$DATABASE_URL" TEST_RPC_URL="$RPC_URL" \
  go test -race -count=1 ./internal/api -run TestAPIWithLocalChain
```

Export `DEPLOYMENT_MANIFEST` before running. The test creates its own database
within the disposable PostgreSQL instance. It needs a loopback Anvil on chain
31337, uses only test wallets, and restores its Anvil snapshot on exit.

The live test drives HTTP/WS, Indexer, and Worker through confirmed MINT,
COMPLEMENTARY, and MERGE trades. It also checks one market from registry
creation through wallet split and merge, UMA proposal and payout, and wallet
redemption, including confirmed REST positions and collateral accounting.

For the Worker settlement/reorg cases, use the same environment and run
`go test -race -count=1 -v ./integration`. From the repository root, with
Foundry and the vendored contract dependencies installed, run
`python3 scripts/smoke-contracts.py` for the live UMA dispute/DVM path and
NegRisk split, merge, conversion, finalization and redemption. That script
launches its own isolated Anvil.
