# PredictMarket：AI 全栈开发计划

目标：用 AI 辅助开发一个可复现的预测市场。用户用自己的钱包签名，链下订单簿撮合，链上非托管结算；既支持普通 YES/NO 市场，也支持固定选项、单赢家的 NegRisk 事件。两类市场均走完建市、交易、结果报告和赎回。AI 用于任务拆分、编码和验证，不参与撮合、资金结算或结果判定。

**完成定义**：在本地 Anvil 上，用两个钱包从零演示二元市场的部分成交、撤单、结果报告和赎回，再演示三选项 NegRisk 的转仓、交易和单赢家结算。演示能用脚本复现；链下匹配与链上确认分别可见。不使用真实资金，不连接 Polymarket 主网交易。

## 1. 对照源码，划清版本和范围

本地参考快照来自 `blockchainlearn` 提交 `11afc50`。它包含三套合约源码，不包含生产链下撮合引擎；学习站页面用于理解背景，不作为生产实现证据。

| 能力 | 本地阅读入口 | 项目取舍 |
| --- | --- | --- |
| 二元代币与报告 | [IConditionalTokens](../../blockchainlearn/polymarket/source/ctf-exchange-v2/src/adapters/interfaces/IConditionalTokens.sol)；[CTF 生命周期测试](../../blockchainlearn/polymarket/source/neg-risk-ctf-adapter/src/snapshots/ConditionalTokens.snap.sol) | 复用 Gnosis CTF；用 `prepareCondition`、`splitPosition`、`mergePositions`、`reportPayouts`、`redeemPositions` 串闭环。 |
| V1 订单语义 | [V1 OrderStructs](../../blockchainlearn/polymarket/source/ctf-exchange/src/exchange/libraries/OrderStructs.sol)；[V1 Trading](../../blockchainlearn/polymarket/source/ctf-exchange/src/exchange/mixins/Trading.sol) | 用来理解签名订单、订单撤销和历史字段；不混入 V2 签名格式。 |
| CTF Exchange V2 | [matchOrders](../../blockchainlearn/polymarket/source/ctf-exchange-v2/src/exchange/CTFExchange.sol)；[Trading](../../blockchainlearn/polymarket/source/ctf-exchange-v2/src/exchange/mixins/Trading.sol)；[Hashing](../../blockchainlearn/polymarket/source/ctf-exchange-v2/src/exchange/mixins/Hashing.sol) | 合约校验并结算 operator 提交的撮合结果。参考三种结算路径与域隔离；价格时间优先、订单簿、排队和恢复是本项目自行设计的。 |
| Standard NegRisk | [NegRiskAdapter](../../blockchainlearn/polymarket/source/neg-risk-ctf-adapter/src/NegRiskAdapter.sol)；[MarketDataManager](../../blockchainlearn/polymarket/source/neg-risk-ctf-adapter/src/modules/MarketDataManager.sol) | 复用 Adapter 的 `prepareMarket`、`prepareQuestion`、`convertPositions`、`reportOutcome`；项目负责冻结集合并确保恰好一个赢家。 |
| 预言机接入 | [NegRiskOperator](../../blockchainlearn/polymarket/source/neg-risk-ctf-adapter/src/NegRiskOperator.sol)；[IUmaCtfAdapter](../../blockchainlearn/polymarket/source/neg-risk-ctf-adapter/src/interfaces/IUmaCtfAdapter.sol) | 本地有报告入口和 UMA 接口，不含完整 UMA 适配器。用本地预言机复现提议、争议、终局；真实 UMA 集成是进阶项。 |
| 合约验收参考 | [MatchOrders.t.sol](../../blockchainlearn/polymarket/source/ctf-exchange-v2/src/test/MatchOrders.t.sol)；[NegRiskCtfCollateralAdapter.t.sol](../../blockchainlearn/polymarket/source/ctf-exchange-v2/src/test/NegRiskCtfCollateralAdapter.t.sol) | 参考资产变化和回滚用例，不把上游测试运行结果当作本项目的验证。 |

**版本口径**：[CLOB V2 迁移](https://docs.polymarket.com/v2-migration)中的 CTF Exchange V2 / pUSD，与[原生 Polymarket Protocol V2](https://docs.polymarket.com/migrate/polymarket-v2/overview)中的 `PositionManager` / `ExchangeV3` 是不同层面的版本。官方[仓位说明](https://docs.polymarket.com/trading/positions/how-positions-work)同时区分 CTF token ID 和原生 Position ID。本项目复现 CTF 路径的核心行为，不承诺生产 API、签名、地址或原生 Protocol V2 兼容。若做扩展，按仓位系统和市场类型选路由，不只看 `negRisk`。

**依赖与许可**：本地三个快照的 `lib/` 未带实际依赖；工程初始化时从上游固定 CTF、NegRisk 和 Solidity 依赖版本、编译器与部署产物来源。NegRisk 核心合约为 MIT，复用时保留许可和署名；CTF 检查其上游许可。V2 Exchange 是 BUSL-1.1，作为阅读参考，不复制到本仓库。

## 2. 架构与技术栈

```mermaid
flowchart LR
    subgraph Client["客户端"]
        Web["Next.js 前端"]
        Wallet["用户钱包"]
        Web <-->|"签名与交易"| Wallet
    end

    subgraph APIProcess["Go API 进程"]
        API["REST / WebSocket"]
        Writer["订单单写者"]
        Matcher["CLOB 撮合核"]
        API -->|"下单 / 撤单"| Writer
        Writer <-->|"有序命令 / 撮合结果"| Matcher
    end

    Store[("PostgreSQL")]

    subgraph WorkerProcess["Go Worker 进程"]
        Settle["结算任务"]
        Indexer["链上索引与对账"]
    end

    subgraph EVM["EVM 合约（本地 Anvil）"]
        Exchange["DemoExchange（普通 / NegRisk）"]
        CTF["Gnosis CTF"]
        NegRisk["NegRisk Adapter"]
        Reporter["本地预言机与报告合约"]
        Exchange -->|"普通结算"| CTF
        Exchange -->|"NegRisk 结算"| NegRisk
        NegRisk -->|"仓位与 payout"| CTF
        Reporter -->|"二元报告"| CTF
        Reporter -->|"单赢家报告"| NegRisk
    end

    Web <-->|"/v1 REST 与 WS"| API
    API <-->|"盘口快照 / 私有状态"| Store
    Writer <-->|"事务提交 / 恢复重放"| Store
    Store -->|"outbox 结算意图"| Settle
    Settle -->|"operator 提交 matchOrders"| Exchange
    Wallet -->|"拆分 / 合并 / 赎回"| CTF
    Wallet -->|"NegRisk 仓位操作 / 转仓"| NegRisk
    Wallet -->|"结果提议 / 挑战"| Reporter
    Exchange -->|"成交事件"| Indexer
    CTF -->|"仓位与兑付事件"| Indexer
    NegRisk -->|"转仓事件"| Indexer
    Indexer -->|"确认状态 / 对账结果"| Store
```

| 层 | 选型 | 职责 |
| --- | --- | --- |
| 前端 `apps/web` | Next.js + TypeScript、wagmi/viem | 市场列表、规则、双边深度、下单、订单和持仓。NegRisk 用事件页聚合子市场，提供转仓预览。 |
| 后端 `backend/cmd/api` | Go `net/http` + PostgreSQL `pgx/v5` + `coder/websocket` | 市场元数据、钱包签名登录、订单/撤单命令、行情和私有订单流；不保存用户私钥。 |
| 撮合 `backend/internal/matcher` | 独立 Go 包、整数定点数 | 接收有序命令，产出盘口变更和撮合意图；不直接访问 DB、RPC 或系统时钟。 |
| 结算与索引 `backend/cmd/worker` | Go + `go-ethereum` | 预检交易、提交和追踪链上结算、扫描规范链事件、对账和恢复。 |
| 合约 `contracts` | Solidity + Foundry + Anvil | CTF、NegRisk Adapter、本地 `MockUSD`、自写精简 Exchange 和本地结果报告合约。 |

先用单仓库：`apps/web` 用 pnpm，`backend` 共用一个 `go.mod`，构建 API 和 worker 两个进程。撮合包由 API 内的单写者驱动，不急于拆服务；PostgreSQL 是链下订单和撮合日志的事实来源，链上是余额、最终成交、payout 的事实来源。不先上 Kafka、Redis、跨链、托管账户、真实稳定币和做市奖励。

### 前端和 API

- 市场列表和详情显示截止时间、规则版本、来源、YES/NO 可成交价格和深度；区分最新成交、盘口中间价和可成交价，不把仿真报价当成真实概率。
- 交易面板展示授权对象、签名订单、限价和最大支出；区分“已挂单”“已匹配待上链”“链上已确认”“失败”。余额/仓位以链上确认状态为准，单独展示软占用。
- REST 统一使用 `/v1`：公共事件、市场、盘口查询，私有下单/撤单和钱包订单、成交、仓位查询。订单 EIP-712 签名与会话登录分开验签。路由、鉴权及状态约定见 [后端 v1 接口设计](API_DESIGN.md)。
- `/v1/ws` 按 `conditionId` 发公开深度增量，私有订阅只接收会话钱包的订单和成交进度。使用 `bookSeq`，订阅后缓存增量、拉快照并衔接；序号断档重新取快照，避免断线后显示旧盘口。
- 核心数据：`events`、`markets`、`orders`、`fills`、`reservations`、`settlement_batches`、`settlement_results`、`chain_logs`、`outbox`。市场保存 `questionId`、`conditionId`、YES/NO token IDs、`rulesHash` 和结算配置；NegRisk 另有链上 `marketId` 以及稳定的 `outcomeIndex`。链上数量和 token ID 使用十进制字符串，地址和哈希使用十六进制。

## 3. 撮合、结算与恢复

### 链下订单簿

每个二元 `conditionId` 只维护一套以 YES 报价为坐标的订单簿，保留原始签名订单；NegRisk 的每个子市场仍是独立订单簿。例：买 NO 限价 0.40 折算为 YES 卖盘 0.60，不代表用户授权卖出 YES。

| 原始订单 | 规范化盘口 |
| --- | --- |
| 买 YES @ p | YES 买盘 @ p |
| 卖 YES @ p | YES 卖盘 @ p |
| 买 NO @ p | YES 卖盘 @ 1-p |
| 卖 NO @ p | YES 买盘 @ 1-p |

固定 tick `0.01`、份额步长 `0.01`、6 位小数最小单位、首版零费率。Go 撮合用整数 tick 和有上限的 `int64` 最小单位，检查转换和累加溢出；链上金额和 ID 解码保留 `math/big.Int`，只在校验范围后将撮合数量转换为 `int64`。选定的 tick/步长组合可精确表达成交金额，无需浮点舍入。价格优先，同价按服务端接纳序号 FIFO；以挂单方规范化价成交，按原始 side/token 生成结算。维护一个簿，UI 的 YES/NO 视图互为镜像，不重复计算深度。

| 路径 | 可成交条件 | 每份示例，零费率 |
| --- | --- | --- |
| `COMPLEMENTARY` | 同 token 买价 >= 卖价 | 买 YES 0.62，已有卖 YES 0.60；以 0.60 转移已有 YES。 |
| `MINT` | 同条件的买 YES + 买 NO >= 1 | 已有买 YES 0.60，新买 NO 0.45；实际付 0.60 + 0.40，拆出一对并分别交付。 |
| `MERGE` | 同条件的卖 YES + 卖 NO <= 1 | 已有卖 YES 0.58，新卖 NO 0.38；合并一对得 1，实际分 0.58 + 0.42。 |

1. 接纳：验签、校验市场/链/交易合约/限价步长/有效期，读余额和 allowance，按钱包与资产做软预留。订单 hash 去重；预留覆盖最坏限价支出或应卖份额，跨市场重复占用同一资产时也要原子检查。
2. 排队：初版由单个 Go goroutine 串行处理撮合命令，并发留给 HTTP、WS 和 RPC 等 I/O。保存命令及输入序号；盘口状态、撮合意图、预留更新、outbox 同一 DB 事务提交。从快照和有序事件恢复，时间推进/过期也作为明确输入。以后按 `conditionId` 分片时仍保持每个订单簿单写。
3. 执行：首版 GTC、部分成交、撤单；其余份额在限价簿中排队。GTD 在指定时间过期；FAK 立即吃可成交量并撤余量；FOK 在同一命令内预演全量及批次上限，不够则不改簿，足量走一笔原子交易。后两者也有明确滑点限价，不是无限价市价单。
4. 撤单：API 按序移除未匹配余量，并阻止失败的成交余量回挂；不撤销已进结算流程的 fill。项目可提供 maker 的链上 hash 作废交易，确认后阻止未执行 fill；与成交冲突以链上执行顺序为准。这是 demo 自己的机制，不宣称与 CTF Exchange V2 的用户暂停/撤单兼容。

### 链上结算

- 自写 `DemoExchange`，借鉴 EIP-712 签名及批量结算界面；只支持 EOA。使用自己的 domain、`chainId`、`verifyingContract`，签名字段为 `salt`、`maker`、`tokenId`、`side`、`makerAmount`、`takerAmount`、`deadline`。GTC 的 deadline 为闭市时间；缩短有效期用 GTD。项目以填充**份额**记 partial fill，不复用 CTF Exchange V2 以 `makerAmount` 表达的 fill 参数。
- 合约校验 operator 角色、签名/资金所有者、同条件正确 token、订单未过期/作废、限价、闭市时间、累计不超签名份额、批次大小和资产授权。每笔结算原子执行；不能依靠后端校验资金安全，也不声称链上能证明 FIFO 公平性。
- 两类市场用同一结算逻辑、不同实例及配置：标准 CTF 用 `MockUSD` 作为交易和 CTF 抵押品；NegRisk 用 `MockUSD` 交易，但 CTF position ID 按 Adapter 的 `WrappedCollateral` 派生。两类的 split/merge/redeem 和交易授权目标必须分别正确。NegRisk 跨条件转换是用户单独调用，不构成跨市场撮合。

### 上链、失败和恢复

- `MATCHED -> SUBMITTED -> MINED -> CONFIRMED` 是成交状态，不等同订单开闭状态。成交尚未确认时不得增加可花余额；每笔订单初版最多一个 in-flight 批次，剩余量的原始优先序不丢失。
- worker 以 `batchId` 幂等消费 outbox，模拟 call 后发送；先持久化 operator nonce、签名交易和 tx hash，再广播。同 nonce 恢复/替换前检查 receipt 与链上订单状态，不因 RPC 超时用新 nonce 重发同一撮合意图。
- 非托管余额可能在撮合后被转走或撤授权。失败区分可重试和不可成交；确定交易不再可能执行后释放挂起预留，重新验资并按原序恢复仍有效的订单，拒绝失效订单。已撤单/过期余量不回簿，FAK/FOK 的失败成交也不自动转成 GTC。
- 索引保存 `(chainId, txHash, logIndex)` 和 block hash，配置确认深度；区块失去规范性时按共同祖先回滚派生视图、重放，再核对余额与 fill。确认深度降低重组风险，不是绝对最终性承诺。

## 4. 建市、结果报告与 NegRisk

### 二元市场

1. 固定问题、来源、时区、截止/最早提议时间及模糊情况处理，锚定 `rulesHash`。以本地报告合约为 oracle 注册 `prepareCondition(oracle, questionId, 2)`；CTF 中按 YES/NO 的 `indexSet` `1`/`2` 派生两个仓位 ID。
2. `1 MockUSD -> 1 YES + 1 NO`；反向合并一对回到抵押品。用户可直接拆/合，也可以由撮合 `MINT`/`MERGE` 触发。
3. 闭市后，测试预言机接收结果提议和证据摘要，开启挑战窗口；无争议到期可 finalize，有争议则由明确的 demo 仲裁角色给出终局。真实 UMA 的保证金、重提议、DVM 等不由这个 mock 提供。参考[官方结果报告说明](https://docs.polymarket.com/concepts/resolution)。
4. 只有报告合约能将终局写入对应 CTF `reportPayouts`。YES 为 `[1,0]`、NO 为 `[0,1]`；只有规则明订无效或平局按半额赎回的普通二元市场才使用 `[1,1]`。`redeemPositions` 依据链上 payout；未确认报告不能在 UI 显示可赎回。

### 固定选项 NegRisk

- 数据结构是一个事件加 N 个 YES/NO 子市场，不是一个直接可交易的 N 槽 CTF。首版设 N 为 2 至 8，选项互斥且穷尽。`Other` 可在开盘前明确定义为普通选项；不做 Augmented NegRisk 的占位选项或动态新增。
- `FixedEventOracle` 在同一笔交易中调用 `NegRiskAdapter.prepareMarket(0, metadata)`、登记全部 `prepareQuestion` 并冻结选项，避免部分选项已可直接转换、随后又新增选项。它是该市场唯一授权报告方，不暴露冻结后追加路径。Adapter 自身只限制不能报告第二个 YES，不会自动避免所有选项为 NO。
- 用户选择同事件的 `k` 个 NO，每种转相等份额 `q`。零费率下，`convertPositions(marketId, indexSet, q)` 得到剩余每个选项的 `q YES`，另释放 `(k - 1) * q` 抵押品。例：`2 NO_A + 2 NO_B -> 2 YES_Other + 2 MockUSD`。`indexSet` 是事件内选项的 bitmask，不是单个 CTF 的 YES/NO index set；预览需检查余额、授权和选项索引。
- 预言机对**事件赢家索引**完成提议和争议流程。终局后从同一个有效索引推导全部子市场结果，一笔交易向 Adapter 报告赢家为 YES、其他为 NO。拒绝越界、重复终局和 `[1,1]`；规则不能唯一落到赢家时进入待仲裁，不用全 NO 当兜底。各 CTF 子市场在 payout 确认后分别赎回。参考[官方 Standard/Augmented NegRisk 说明](https://docs.polymarket.com/concepts/negative-risk)。

## 5. 并行开发与集成验收

按依赖和验收推进，不设固定工期或截止日期。任务图、各 Agent 的独占目录、输入和交接产物见 [多 Agent 并行开发计划](AGENT_PLAN.md)。以下关口约束真实联调顺序，不代表模块开发必须排队。

| 集成关口 | 开发方式 | 验收标准 |
| --- | --- | --- |
| `G0` 共享基线 | 协调者建立 Git 基线、Go/pnpm/Foundry 环境骨架和共享契约 | 各 Agent 使用同一份 REST/WS 样例、EIP-712 验签向量、Go 命令/结算回传及部署清单格式。 |
| `G1` 二元市场闭环 | Go 撮合、API、Worker、前端、合约和测试各自并行，最后接真实部署 | 用两个钱包完成 GTC、部分成交/撤单、三类链上结算、结果报告和赎回。链上余额与界面一致，重复签名不重复挂单。 |
| `G2` NegRisk 与可靠性 | NegRisk 合约可与二元市场并行；`G1` 后 NegRisk 联调与失败恢复并行 | 验证冻结选项、至少两种 NO 转换和单赢家兑付；模拟撤授权、重启、重复投递与链重组，订单和实际 fill 可对账。 |
| `D1` 可复现交付 | 整理 README、Mermaid 图、复现脚本、CI、基准和演示 | 从干净环境跑通两类市场及一个失败恢复案例。GTD/FAK/FOK 独立作为可选增强，不阻塞核心交付。 |

**关键测试**：Foundry 覆盖签名的链/合约域隔离、限价、超填拒绝、顺序撤单、非授权报告、NegRisk bitmask/余额边界和最终兑付；Go 表驱动测试覆盖规范化盘口、同价 FIFO、部分成交、重复命令、预留释放与确定性重放，CI 在 `backend` 运行 `go test -race ./...`。前端、Go 后端和合约共用 EIP-712 验签向量，端到端覆盖两个钱包到链上余额的完整闭环。参考学习站的[CTF/NegRisk](../../blockchainlearn/polymarket/03-ctf-negrisk.html)、[CLOB](../../blockchainlearn/polymarket/04-clob-matching.html)、[UMA](../../blockchainlearn/polymarket/05-uma-oracle.html)章节，不以图解替代合约事实。

## 6. AI 协作与交付

- **任务拆分**：每个 Agent 领取一个可独立验收的任务，在独立 worktree 只改负责的目录。共享接口、迁移、锁文件和公共部署由协调者合并；签名变更要同步更新接口文档和跨端验签向量。
- **演示主线**：Alice 买 YES 10 份 @ 0.60，Bob 买 NO 6 份 @ 0.40，链上 MINT 6 份、余 4 份可撤。报告结果后赎回；再展示 A/B/Other 的两种 NO 转换、唯一赢家、最终兑付。展示一次撤授权导致结算失败后如何对账。
- **可验证指标**：固定种子重放 10,000 条下单/撤单/成交指令，比较盘口和余额投影；用 Go benchmark 记录撮合核耗时和分配次数。记录机器、数据分布，并分别计量接纳到撮合、撮合到链上确认的吞吐量和 p50/p95/p99，避免把本地结果写成主网性能。
- **验收记录**：记录改动、实际运行的验证命令及结果、仍未验证的路径。保留短 ADR 解释为什么采用链下撮合/链上结算、单一规范化盘口，以及 NegRisk 的冻结与单赢家约束。

核心闭环完成后再选一个扩展：真实 UMA 测试环境集成、按链上仓位系统适配原生 Protocol V2，或用 `pprof` 定位并优化 Go 撮合核的实测热点。不要把缺少证据的范围扩张写成项目亮点。
