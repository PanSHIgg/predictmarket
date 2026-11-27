# PredictMarket

PredictMarket 是一个以 **Polymarket 为参考蓝本** 的预测市场项目。核心目标是复刻 Polymarket 的链上机制与用户旅程，包括：

- CTF（Gnosis Conditional Token Framework）二元结果代币与 NegRisk 多选市场；
- 使用真实 UMA Optimistic Oracle V2 / VotingV2（DVM）做提议、争议、commit/reveal 投票、结算与赎回；
- 基于 ERC-1271 智能账户与 relay 的 gasless 登录/交易体验；
- 中心化限价订单簿 + 链上原子结算的混合交易形态；
- 支持二元市场与“多选其一” NegRisk 市场；
- 后端、数据库、前端与运维部署按实际开发计划逐步落地。

> 参考对象：<https://polymarket.com/>  
> 该项目不是对 Polymarket 的复制粘贴，而是按其行为与机制做工程化重实现。

## 当前阶段

当前仓库处于 **Wave 5 oracle hardening 完成状态**：链上核心机制、三 voter DVM quorum 和权限收敛已经实现并通过 Foundry 与本地 Anvil smoke 验证，包括：

- 二元市场的 MINT / MERGE / Complementary 原子撮合结算；
- NegRisk 多选市场的 split / convert / redeem 机制；
- ERC-1271 智能账户与 relay 交易；
- EIP-712 订单签名与回放保护；
- UMA OO 提议/争议、二次争议后 DVM commit/reveal、结算和赎回；
- NegRisk operator 的延迟两阶段落地。

详细的阶段拆解见 `BUILD_PLAN.md`，当前进度见 `progress.md`。

## 仓库结构

- `contracts/`：Foundry 合约工程
- `scripts/`：构建、导出、fixture 校验、smoke 脚本
- `spec/`：规格与签名/结算 fixture
- `BUILD_PLAN.md`：实施计划
- `API_DESIGN.md`：后端 API 设计草案
- `progress.md`：当前开发进度

## 开发环境约定

**必须使用 WSL Ubuntu** 执行构建、测试和本地链操作。

参考约束见 `AGENTS.md`。推荐方式是：

```bash
wsl.exe --distribution ubuntu --cd /mnt/e/workspace/github/predictmarket -- bash -lc '<command>'
```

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
- `UmaCtfAdapter`：把 CTF 问题接入 OO，并在争议后 reset；
- `NegRiskOperator`：把 adapter 结果落地到 NegRisk 市场，且有 `DELAY_PERIOD` 与 emergency 路径。

关键语义：

- `closeTime` 不由 OO 直接拒绝过早 propose；它写入 ancillary data，并由交易所/登记系统约束交易结束时间。
- `UNKNOWN = 0.5 ether` 在二元市场下会触发半额赎回；在 NegRisk 场景会被 operator 视为非法并走恢复路径。
- 二次争议后 reward 进入 refund 语义，registry 侧可通过 `sweepRewardToken` 回收。
- `UmaCtfAdapter` 的 emergency pause/flag 有 `EMERGENCY_SAFETY_PERIOD = 2 days`，只有在该期限到达后才能由 oracle admin 写入 emergency payouts。当前锁定的 vendored `NegRiskOperator.DELAY_PERIOD` 为 **0**：代码仍保留 report→resolveQuestion 两阶段调用与 emergency 分支，但本仓库 pin 的上游版本没有额外延迟窗口，文档不得把它描述为非零安全期。

### 本地部署信任模型与权限边界

本仓库只部署本地测试栈，不声称复刻主网治理主体。`umaAdmin` 是本地链上对 **UMA Governor/治理边界与 Polymarket operational multisig** 的显式替身：

- `Finder`、`VotingV2`、`VotingToken`、UMA `Registry`、`Store`、identifier/collateral whitelist 的 durable owner/role 全部移交给 `umaAdmin`；
- 两个 `UmaCtfAdapter` 与 `NegRiskOperator` 的 emergency/pause admin 是 `umaAdmin`；`FixedEventRegistry` 另外保留 operator admin，因为 `createEvent` 必须原子准备 NegRisk market/question；
- deployer 只在部署交易中临时持有 owner/minter/ContractCreator/admin，用脚本结束前移除或转移；不得保留投票权代币、铸币权或 emergency 权限；
- 本地 DVM 使用三个独立 voter，各质押 `100 ether` VotingToken，GAT 为 `150 ether`、SPAT 为 50%。VotingV2 使用严格大于判断，因此单个 voter 不能结算，任意两个一致 voter 可以结算，三票中的 2-of-3 多数获胜；
- `MockUSD` 的 market-admin minter 只是本地测试抵押品水龙头，不属于生产信任假设；
- emergency admin 是真实 powerful key：它可以暂停/flag 并在 adapter 的 2 天 safety period 后写入结果，因此本地测试把该权限集中给 `umaAdmin` 是为了显式建模，而不是消除信任假设。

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

- `contracts-test`
- `scripts-test`
- `typecheck`
- `lint`
- `test`

### 本地 smoke

```bash
make contracts-smoke
```

`contracts-smoke` 会：

1. 启动一个 disposable loopback-only Anvil；
2. 用新的 `DeployDemo` 八地址签名部署完整 UMA/CTF/NegRisk 栈（三个独立 voter）；
3. 调用 `export-contracts.py` 导出 ABI 与 manifest，并做链上权限矩阵断言；
4. 跑 binary mint、relay、NegRisk conversion、两名 voter 的 UMA 争议 commit/reveal 与赎回；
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
- 导出结果包含 14 个 ABI；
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
- `scripts/check-go-ethereum-version.py`：校验 go-ethereum 版本约束

## 规格与 fixture

`spec/fixtures/binary-mint.json` 是离线签名与结算样例。注意：

- 其中签名字段不可随意改动；
- `deployment` 字段仅是元数据，用于描述当前 profile 关系；
- 现已改为 `registry` / `umaCtfAdapter` 语义，不再使用旧 `reporter`。

## 文档

- `BUILD_PLAN.md`：实施计划
- `API_DESIGN.md`：接口设计草案
- `progress.md`：开发进度与验收记录
