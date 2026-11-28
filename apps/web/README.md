# PredictMarket Web

The frontend defaults to the Go API. Run API, Indexer, and Worker against the
same deployment and PostgreSQL as described in [Backend API](../../backend/API.md).
For local services, use `docker compose -f compose.local.yaml` from the repo root.
Verify the API's `/readyz` before starting the web app.
Markets appear after an admin creates and registers them and the Indexer
reaches confirmation depth. Separate deployments have separate catalogs.
If Anvil only mines on demand, mine additional blocks on the local RPC
so the Indexer can confirm registrations and settlement receipts.

In WSL Ubuntu, from `apps/web`:

```sh
pnpm install --frozen-lockfile
NEXT_PUBLIC_API_BASE=http://127.0.0.1:8080 \
NEXT_PUBLIC_CHAIN_RPC_URL=http://127.0.0.1:8545 \
pnpm dev --hostname 127.0.0.1 --port 3000
```

Open `http://127.0.0.1:3000`. The API's `PREDICTMARKET_WEB_ORIGIN` must be
that exact origin. Do not mix `localhost` with `127.0.0.1`: credentialed
HTTP and WS both need the session cookie and the configured allowed origin.
Use [`.env.example`](.env.example) for override names; rebuild or restart after
changing public environment variables. `NEXT_PUBLIC_ENABLE_TEST_ACCOUNTS=true`
enables the public Anvil test wallets only for a loopback API and RPC on chain
31337. Never use the test accounts for real assets.

Books synchronize REST snapshots with acknowledged, sequence-checked WS
updates. The UI keeps five levels per side and leaves unused rows blank.
Private WS events invalidate the authenticated wallet's order, fill
and position queries. Signed orders still require an active matching signer,
even if the session cookie can be restored.

`NEXT_PUBLIC_API_MODE=mock` opts in to the standalone Demo. On local Anvil, use
**Connect wallet** and open a market's **Positions** or **Resolution** view.
Actions are signed by the active wallet and read from the Indexer after confirmation.
An ERC-20 or ERC-1155 approval may be needed before the first action. UMA voting
requires an already-staked voter and the same browser for commit and reveal.
Closing a market stops new orders, not Split or Merge. Those position tools
remain available before payout; Redeem becomes available after CTF payouts
are confirmed and the active funding account owns redeemable shares.
With `NEXT_PUBLIC_ENABLE_TEST_ACCOUNTS=true`, the Connect wallet menu offers
disposable local accounts, including the first two pre-staked UMA voters.
Enable block production on your **local test instance** if it only mines
transactions on demand: `cast rpc --rpc-url "$RPC_URL" evm_setIntervalMining 1`.
The app waits for the API's configured confirmation depth after each write.

Trading defaults to the sponsored smart account. Configure the API's
`RELAYER_ADDRESS` to match the worker's relayer signer. Deployments, allowances,
and position operations use the relay API; the owner signs authorizations and
orders without spending ETH. Sponsored requests never fall back to direct
transactions. The header separates wallet and trading balances, and the wallet
menu shows the trading account address for funding. The local admin can fund
that address before it is deployed. The app has no Mint button.

To send an unsupported call (including UMA actions on this deployment) from
your external wallet, select **Direct** in the wallet menu. That mode pays gas
from the connected wallet. Its MockUSD is held separately; this ERC-20 cannot
move balances to a smart account without a wallet transaction. Market creation
and emergency oracle administration remain administrator contract operations.
