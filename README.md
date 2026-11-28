# PredictMarket

**简体中文** | [English](i18n/README.en.md)

## 项目介绍

PredictMarket 是一个受 [Polymarket](https://polymarket.com/) 启发的预测市场项目，支持二元市场和「多选其一」的 NegRisk 市场。Go 后端维护限价订单簿并通过 WebSocket 推送更新，成交由链上合约原子结算。Web 支持钱包登录、下单撤单、仓位拆分与赎回，以及通过 UMA Optimistic Oracle V2 和 DVM 跟踪结果提议、争议和投票。

交易默认使用 ERC-1271 智能账户和 relayer 代付。本仓库面向本地测试链，不用于真实资金。

![Bitcoin 市场的实时订单簿和限价单面板](asset/bitcoin-order-book.png)

<details>
<summary>更多截图：市场列表和 UMA 决议</summary>

截图来自本地 Anvil 环境，盘口由测试钱包通过真实撮合 API 生成。

![二元和 NegRisk 市场列表](asset/markets.png)

![UMA 决议页的待提议状态与规则](asset/uma-resolution.png)

</details>

## 本地运行

**环境**：Linux（Windows 使用 WSL2 Ubuntu）、Docker Compose、Foundry、Go 1.26.5、Node.js 24 和 pnpm 10。

### 1. 启动数据库、测试链和后台任务

在仓库根目录执行。首次运行从 Compose 模板生成本地配置，不覆盖已有配置。

```bash
make contracts-install
test -f compose.local.yaml || cp compose.yaml compose.local.yaml
docker compose -f compose.local.yaml up -d --build indexer worker
mkdir -p .local/contracts
docker compose -f compose.local.yaml cp deployer:/out/deployment.json .local/contracts/deployment.json
```

### 2. 启动 API

在另一个终端从仓库根目录执行。若改了 Compose 端口，同步调整连接地址。

```bash
DATABASE_URL=postgres://predictmarket:local-only@127.0.0.1:5432/predictmarket \
RPC_URL=http://127.0.0.1:8545 \
DEPLOYMENT_MANIFEST="$PWD/.local/contracts/deployment.json" \
RELAYER_ADDRESS=0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266 \
make api
```

### 3. 启动 Web

等 `http://127.0.0.1:8080/readyz` 返回成功后，在新终端执行：

```bash
cd apps/web
pnpm install --frozen-lockfile
NEXT_PUBLIC_ENABLE_TEST_ACCOUNTS=true pnpm dev --hostname 127.0.0.1 --port 3000
```

打开 [http://127.0.0.1:3000](http://127.0.0.1:3000)。新部署的市场列表在管理员注册市场并由 Indexer 确认后才会显示。只想预览界面，可用 `NEXT_PUBLIC_API_MODE=mock` 启动 Web，无需后端。

停服时按 `Ctrl+C` 退出 Web 和 API，再从根目录运行 `docker compose -f compose.local.yaml stop`。数据库卷会保留；若要保留测试余额和仓位，请在停止默认内存 Anvil 前导出链状态。

进一步说明：[前端配置](apps/web/README.md) · [后端 API](backend/API.md) · [技术笔记](docs/technical-notes.md)
