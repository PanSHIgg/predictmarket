# PredictMarket 技术笔记

[项目介绍与本地运行](../README.md) · [English README](../i18n/README.en.md)

## 合约架构（当前真实版本）

### 1. CTF / NegRisk

- `ConditionalTokens`：二元 outcome token 框架。
- `NegRiskAdapter`：把多个二元市场聚合成“多选其一”市场，负责 `splitPosition` / `mergePositions` / `redeemPositions` / `convertPositions`。
- `WrappedCollateral`：NegRisk 体系下的包装抵押品，由 `NegRiskAdapter` 构造时内部创建。
- `BinaryMarketRegistry`：二元市场注册入口。
- `FixedEventRegistry`：固定选项事件注册入口。

### 2. 真实 UMA 预言机面

当前不再使用“proposer / arbiter / challenge”旧模型，而是完整的 UMA 路径：

- `OptimisticOracleV2`：permissionless 价格提议与争议入口；
- `VotingV2`：DVM commit/reveal 投票；
- `MarketUmaCtfAdapter`：项目的 OO V2 requester，经提议回调校验闭市时间和价格，保留争议后重开及 DVM 路径；
- `NegRiskEventOperator`：收集各选项的 UMA 报告，校验完整性及唯一赢家，等待后一次性写入 CTF。

关键语义：

- `closeTime` 写入链上状态和 ancillary data。OO 回调拒绝闭市前的提议；交易所拒绝闭市或已落地赔付的市场。二元建市可安全复用已经准备但未结算的同一 CTF 条件。
- 二元市场允许 `UNKNOWN = 0.5 ether`，按半额赎回。NegRisk 只接受 YES/NO 提议；DVM 返回不支持的价格时，adapter 用该请求退回的 reward 重开请求，不会写入赔付。
- 争议后的 reward 可用于重开请求；正常落地时，尚存的退款返回 registry，管理员可通过 `sweepRewardToken` 回收。
- NegRisk 全部报告到齐且恰好一个 YES 时，`finalizeEvent` 才能在本地 `DELAY_PERIOD = 60` 秒后原子落地。全 NO、多个 YES 或缺少报告都不会写入任何子市场的 payout。
- 二元应急赔付至少等到闭市及 flag 中较晚时点后的两天。NegRisk 没有逐选项应急写入；治理方可在闭市后排程明确的赢家，至少等待两天后才能将整个事件原子落地。

### 本地部署信任模型与权限边界

本仓库只部署本地测试栈，不声称复刻主网治理主体。`umaAdmin` 是本地链上对 **UMA Governor/治理边界与 Polymarket operational multisig** 的显式替身：

- `Finder`、`VotingV2`、`VotingToken`、UMA `Registry`、`Store`、identifier/collateral whitelist 的 durable owner/role 全部移交给 `umaAdmin`；
- 二元 `MarketUmaCtfAdapter` 的应急权限和 `NegRiskEventOperator` 的事件应急排程权限都属于 `umaAdmin`；NegRisk requester 没有逐选项应急权限，operator 只接受绑定的 `FixedEventRegistry` 建市；
- deployer 只在部署交易中临时持有 owner/minter/ContractCreator/admin，用脚本结束前移除或转移；不得保留投票权代币、铸币权或 emergency 权限；
- 本地 DVM 使用三个独立 voter，各质押 `100 ether` VotingToken，GAT 为 `150 ether`、SPAT 为 50%。VotingV2 使用严格大于判断，因此单个 voter 不能结算，任意两个一致 voter 可以结算，三票中的 2-of-3 多数获胜；
- `MockUSD` 的 market-admin minter 只是本地测试抵押品水龙头，不属于生产信任假设；
- 应急治理方仍可延后或决定结果。本地 `MockUSD`、120 秒挑战期、DVM 投票配置和测试账户不适用于真实资金；生产需另行设计治理、保证金与挑战期，再做独立审计。

### 3. 交易与结算

`DemoExchange` 是中心化撮合 + 链上原子结算的最小实现：

- 支持 `MINT` / `MERGE` / `Complementary`；
- `MINT` 价格按 YES tick 计价，互补腿 tick 之和为 100；
- fee 公式为 `mulDiv(shares, feeRateBps * takerTick * (100 - takerTick), 100_000_000)`；经济上始终由 taker 承担并受订单 `maxFeeRateBps` 限制，但具体现金流按撮合类型不同：Complementary 中 taker 买时买方额外向 feeReceiver 付款，taker 卖时卖方少收 `quote - fee` 的差额；MINT 中 taker 在锁定本金之外另付 fee；MERGE 中 fee 从释放的抵押品中划给 feeReceiver、taker 只收到 `quote - fee`；
- `SIZE_STEP = 10_000`；
- 订单为 EIP-712 签名；
- 智能账户通过 `SmartAccountFactory` / `SmartAccount` 做 ERC-1271 验证与 relay 调用。

## 构建与测试

### 安装依赖并执行全量检查

```bash
make contracts-install
make check
```

其中 `make check` 包含：

- `forge test` 合约测试；
- `go test -race ./...` 后端测试；
- `scripts/check-order-fixture.py` 离线订单 fixture 的独立结算重算校验；
- 前端生产构建（`pnpm build`）；
- `docker compose config` 校验。

### 后端流水线 benchmark

```bash
make bench-backend    # 或 bash scripts/bench-backend.sh 20x
```

针对**运行中的 compose dev 栈**测量真实流水线性能（共享链与 postgres，但隔离在独立的 predictmarket_e2e 数据库，不与 dev worker/indexer 状态互相污染）:

- `BenchmarkSettlementE2E`:单个结算 intent 端到端延迟分段(insert→SUBMITTED 的 worker 拾取段、SUBMITTED→CONFIRMED 的链上+确认深度段);
- `BenchmarkSettlementThroughput`:N 个 intent 连续打入的持续吞吐;
- `BenchmarkIndexerCatchup`:无 indexer 期间推进链后,全新 indexer 回填的 blocks/sec;
- `BenchmarkOutboxInsert`:outbox 单行写入延迟(未来 API 写者路径)。

基准用 150ms 模拟出块节奏驱动确认深度;worker/indexer 轮询各 200ms,拾取段延迟与轮询间隔线性相关。

实测(i7-12700H,`-benchtime=10x`,无 mock):

| 指标 | 数值 | 构成 |
|---|---|---|
| CLOB 全闭环端到端 | 879.7 ms/op | 撮合 30.41µs(0.0035%)+ pickup 217.5ms + settle 659.4ms |
| 结算延迟(直入 intent) | 723.1 ms/op | pickup 214.0ms(≈worker 轮询周期)+ settle 509.1ms |
| 结算吞吐 | 1.56 intents/sec | worker 近似串行,吞吐由单延迟主导 |
| indexer 回填 | 261.5 blocks/sec | 含真实交易区块,远超真实链产块速度 |
| outbox 写入 | 1.28 ms/op | ~2KB intent JSON 单行插入 |

结论:撮合成本是链上流水线的约三万分之一,端到端延迟由轮询间隔与确认深度主导而非计算;优化方向是 LISTEN/NOTIFY 替代轮询与 worker 并行化,而非撮合核。

### 本地 smoke

```bash
make contracts-smoke
```

`contracts-smoke` 会：

1. 启动一个 disposable loopback-only Anvil；
2. 用新的 `DeployDemo` 八地址签名部署完整 UMA/CTF/NegRisk 栈（三个独立 voter）；
3. 调用 `export-contracts.py` 导出 ABI 与 manifest，并做链上权限矩阵断言；
4. 跑 binary mint、relay、NegRisk conversion、事件级唯一赢家落地、两名 voter 的 UMA 争议 commit/reveal 与赎回；
5. 校验 `deployment.json`、ABI 数量、quorum/权限假设和关键资金守恒。

## 导出脚本

### 生成 ABI 与部署清单

```bash
python3 scripts/export-contracts.py \
  --broadcast contracts/broadcast/DeployDemo.s.sol/31337/run-latest.json \
  --rpc-url http://127.0.0.1:8545 \
  --deployer 0x<deployer> \
  --uma-admin 0x<umaAdmin> \
  --output .local/contracts
```

说明：

- `--broadcast` 模式需要 live local RPC，用来做 immutable 交叉校验；
- 导出结果包含 14 个 ABI；预言机对接使用 `MarketUmaCtfAdapter` 和 `NegRiskEventOperator`。旧部署不会原地更新，需重新部署并导出 ABI；
- 若只做 ABI-only 导出，旧的 `deployment.json` 会被删除，避免 stale manifest 被误用；
- manifest schema 已更新为显式的 `uma` + `profiles.BINARY` / `profiles.NEG_RISK` 结构。

## 部署脚本

`contracts/script/DeployDemo.s.sol` 的本地运行签名是：

```solidity
run(
  address deployer,
  address marketAdmin,
  address umaAdmin,
  address operator,
  address adapterVault,
  address voterOne,
  address voterTwo,
  address voterThree
) returns (address wrappedCollateral)
```

仅限 chainid `31337`。

## 关键脚本

- `scripts/export-contracts.py`：导出 ABI 与本地部署 manifest
- `scripts/smoke-contracts.py`：端到端 smoke
- `scripts/check-order-fixture.py`：校验离线订单 fixture 与独立结算重算
- `scripts/install-contract-deps.sh`：按 pin 安装上游合约依赖并校验 sha256 清单

## 规格与 fixture

`spec/fixtures/binary-mint.json` 是离线签名与结算样例。注意：

- 其中签名字段不可随意改动；
- `deployment` 字段仅是元数据，用于描述当前 profile 关系；
- 现已改为 `registry` / `umaCtfAdapter` 语义，不再使用旧 `reporter`。
