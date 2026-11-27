# PredictMarket Agent Instructions

## WSL Ubuntu Is Required

- Use the WSL2 distribution `ubuntu`. The primary checkout is `/mnt/e/workspace/github/predictmarket`, the same files the Windows IDE sees at `E:\workspace\github\predictmarket`. Do not copy the repository elsewhere.
- Run Git initialization, commits and worktree operations, dependency installation, builds, tests, database operations, deployments, and all project processes inside Ubuntu. From Windows, enter it with `wsl.exe --distribution ubuntu --cd /mnt/e/workspace/github/predictmarket`. The Windows IDE is for editing and viewing files, not running the project.
- Use Linux executables for Go, Node, pnpm, Foundry, and Docker. WSL may inherit Windows paths such as `/mnt/e/nodejs`; check the resolved executables before use.
- Use local test chains and test wallets only. Isolate databases, Anvil ports, and Compose projects between agent worktrees. Do not put secrets or local environment files in Git.

## Parallel Work

- Read `BUILD_PLAN.md`, `API_DESIGN.md`, and `AGENT_PLAN.md` before implementing a task.
- Stay within the task's assigned directories. Coordinate edits to shared protocols, dependencies, migrations, deployment configuration, and CI.
- Report which verification commands ran in Ubuntu, their actual results, and whether they used mocks or real local services.
