# PredictMarket

Local bootstrap for a prediction market with Next.js, a Go CLOB and backend, and Foundry contracts. This baseline provides process entry points and integration fixtures, not a working exchange: the API serves liveness only, the worker is idle, and there is no trading contract deployed yet.

- [Architecture and build plan](BUILD_PLAN.md)
- [API contract](API_DESIGN.md)
- [Parallel Agent tasks](AGENT_PLAN.md)
- [Shared integration fixtures](spec/README.md)

## Develop in WSL Ubuntu

From Windows, enter the same checkout before running project or Git commands:

```powershell
wsl.exe --distribution ubuntu --cd /mnt/e/workspace/github/predictmarket
```

Use Linux Go 1.26.5, Node 24.18.0, pnpm 10.27.0, Foundry 1.9.0, Docker Compose, and Python 3 (fixture verification only). With nvm, run `nvm use` from the repo root. If Go or Foundry is not on the Ubuntu PATH, add `/usr/local/go/bin` and `$HOME/.foundry/bin`. Do not use binaries inherited from Windows.

```bash
make install     # pnpm install from the committed lockfile
make check       # Go race build/tests, Foundry ABI build, fixture signatures, Next build, Compose config
```

Run the following from Ubuntu as needed. The Go API, web, and Anvil commands run in the foreground; stop them with Ctrl-C.

| Command | Local role |
| --- | --- |
| `make api` | Go liveness at `http://127.0.0.1:8080/healthz` |
| `make worker` | Go worker entry point; idle until settlement is implemented |
| `make web` | Next.js development page at `http://127.0.0.1:3000` |
| `make anvil` | Local test RPC at `http://127.0.0.1:8545`, chain ID 31337 |
| `make db-up` | Compose PostgreSQL 16 on `127.0.0.1:5432`, database and user `predictmarket`, password `local-only` |
| `make db-stop` | Stop local PostgreSQL without deleting its volume |

Use `PREDICTMARKET_API_ADDR`, `ANVIL_PORT`, or `PREDICTMARKET_DB_PORT` to avoid local port conflicts. Agent worktrees should also use distinct `COMPOSE_PROJECT_NAME` values. These are local development services; do not use their credentials, sample addresses, or Anvil accounts outside tests.
