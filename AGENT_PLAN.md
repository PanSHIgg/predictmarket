# PredictMarket 多 Agent 并行开发计划

配套 [AI 全栈开发计划](BUILD_PLAN.md) 和 [后端 v1 接口](API_DESIGN.md)。本页定义任务依赖、文件归属和交接产物，不规定工期。表中的代码目录是计划中的写入边界，并不表示已经实现。

**调度原则**：先让一个协调者完成最小共享基线 `G0`，然后按目录并行开发。可以用 mock 提前开发的任务不等真实服务；使用真实合约和数据库的联调必须经过集成关口。mock 通过不等于全链路验收。

## 1. G0：先冻结最小可联调基线

由协调者建立 Git 基线和本地环境骨架，锁定 Go module、pnpm、Foundry 依赖以及 PostgreSQL / Anvil 启动方式。然后把下面的契约和样例作为所有 Agent 的同一基线提交，避免各模块自行发明字段。

| 共享边界 | 开工前的最小交付物 |
| --- | --- |
| 前端与 API | 以接口文档为准，提供 `/v1/markets/{marketId}` 市场详情、签名下单、盘口快照/增量、私有订单和成交状态的 JSON 样例。固定 `conditionId`、`orderHash`、`bookSeq`、`revision`、金额字符串及错误码口径。 |
| 签名 ↔ Go ↔ 合约 | 固定 EIP-712 域、字段类型/顺序、金额单位、`deadline` 与限价公式。提供一组固定测试域、订单、签名、预期 hash，以及跨域验签失败样例。前端、Go 和 Foundry 用同一组向量。 |
| API ↔ Matcher ↔ Worker | 固定 Go 的命令/结果类型及 `batchId`；撮合核只接收有序输入，返回价格档变化和成交意图。定义 outbox payload、结算回传及失败/重组语义，提供一种买 YES 与买 NO 的样例。 |
| 合约 ↔ 钱包/Worker | 固定普通与 NegRisk 结算 profile 的字段、`matchOrders` 接口、事件字段、报告入口和部署清单格式。先给接口/样例 ABI 让各方开工；正式联调时换为编译产物和真实 Anvil 部署地址。 |

共享类型放 `backend/internal/protocol/`，跨端样例放 `spec/fixtures/`，由协调者维护。订单单写者提交订单、成交投影、预留和 outbox；Worker 记录批次和链日志，通过持久化的 `settlement_results` 回传结果，不直接改订单或预留。双方按 `batchId` 和结果版本去重。这条写入边界一开始就固定，不能等到联调时才合并两套状态机。

## 2. 并行任务和集成依赖

箭头表示依赖产物或真实验收的顺序，而非要求所有准备工作串行。例如 `C3` 不阻塞二元闭环，`N1` 的页面和用例可以用样例先做，但真实 NegRisk 联调须等 `G1` 和 `C3`。

```mermaid
flowchart TD
    G0["G0 共享基线"]
    C1["C1 二元仓位与结果报告"]
    C2["C2 Exchange 三种结算"]
    C3["C3 NegRisk 合约"]
    M1["M1 Go CLOB 撮合核"]
    A1["A1 Go API 与订单持久化"]
    W1["W1 结算 Worker 与索引"]
    F1["F1 前端与钱包"]
    Q1["Q1 端到端测试脚手架"]
    G1["G1 普通二元真实联调"]
    N1["N1 NegRisk 真实联调"]
    R1["R1 失败恢复与对账"]
    G2["G2 核心验收"]
    D1["D1 可复现交付"]
    O1["O1 可选订单策略"]

    G0 --> C1
    G0 --> C2
    G0 --> C3
    G0 --> M1
    G0 --> A1
    G0 --> W1
    G0 --> F1
    G0 --> Q1
    C1 --> G1
    C2 --> G1
    M1 --> G1
    A1 --> G1
    W1 --> G1
    F1 --> G1
    Q1 --> G1
    G1 --> N1
    C3 --> N1
    G1 --> R1
    N1 --> G2
    R1 --> G2
    G2 --> D1
    G2 --> O1
```

## 3. 第一批可派发任务

| ID / 主 Agent | 独占写入边界 | 可并行开工的输入 | 独立交付与验收 |
| --- | --- | --- | --- |
| `C1` 二元合约 | `contracts/src/market/`、`contracts/test/market/` | 已锁定的 CTF、MockUSD 与报告接口 | 可部署的二元登记、拆/合、提议/挑战、报告和赎回；有独立 Foundry 用例校验 YES/NO 及非授权报告。 |
| `C2` 结算合约 | `contracts/src/exchange/`、`contracts/test/exchange/` | 签名向量、CTF/Adapter 接口和测试代币；不等 C1 建市流程 | `DemoExchange`、ABI/事件产物；测试实际资产差额、直接成交、MINT、MERGE、超填与错误签名回滚。 |
| `C3` NegRisk 合约 | `contracts/src/negrisk/`、`contracts/test/negrisk/` | 已锁定的 Adapter 与报告回调；使用 fixture oracle/CTF | 冻结选项、单赢家报告和转换用例；枚举赢家验证转换前后兑付相等。无需等普通市场 UI 或撮合。 |
| `M1` 撮合 | `backend/internal/matcher/` | 整数 tick、Go 命令/结果类型和规范化样例；无 DB/RPC | GTC 单簿、FIFO、部分成交、撤单和三类成交意图；同一输入序列重放得到相同结果。 |
| `A1` API 与订单流 | `backend/cmd/api/`、`backend/internal/{httpapi,auth,orderflow,orderstore}/` | REST/WS 样例、Matcher/余额读取接口；用测试替身驱动 | 钱包会话、市场读接口、序列化命令、预留、去重、同事务 outbox 和行情流；重复提交、断线和权限有测试。 |
| `W1` 结算与索引 | `backend/cmd/worker/`、`backend/internal/{settlement,indexer,chainstore}/` | outbox 样例、ABI、模拟 RPC 回执；独立 Anvil 环境 | 批次处理、预检、异步上链、日志索引和持久化回传；同批次重投不产生多笔结算。 |
| `F1` 前端 | `apps/web/` | mock REST/WS、测试链配置、签名和账本样例 | 市场/钱包/订单/仓位页面，以及 NegRisk 事件和转换预览；用 mock 演示断线重建盘口和待确认状态。 |
| `Q1` 端到端测试 | `tests/e2e/` 的测试驱动和公共场景；不改业务实现 | 共享签名向量、部署清单和预期余额变化 | 两钱包场景驱动、断言、故障注入脚手架；先用样例开发，真实回归在 `G1` 和 `G2` 执行。 |

代理数量按资源决定。同类任务可由同一 Agent 负责，但不同 Agent 不同时编辑同一目录。若拆开 `C1/C2/C3`，共用合约接口、依赖和部署脚本仍由协调者合并，不能让三个分支各自改公共配置。

## 4. 真正需要等待的环节

| 关口 | 需要的真实产物 | 合并或验收条件 |
| --- | --- | --- |
| `G1` 普通二元联调 | `C1+C2` 的编译 ABI 与二元部署配置；`M1+A1+W1+F1` 接同一份配置；`Q1` 提供运行入口 | 在 Anvil 用两个钱包验证下单、部分成交/撤单和三种结算路径。核对链上余额、`MATCHED` 到 `CONFIRMED`、报告到赎回，并重连确认盘口一致。 |
| `N1` NegRisk 联调 | `G1` 的通用交易链路与 `C3` 的真实 Adapter/profile | 固定 A/B/Other 子市场共用 API，验证正确 `conditionId`、授权对象、转仓和唯一赢家兑付。改 NegRisk fixture、配置及对应前端，不并行重写通用撮合核。 |
| `R1` 恢复与对账 | `G1` 提供可重放的普通市场交易 | 与 N1 并行测试撤授权、重启、重复投递与链重组。修改主要限于恢复逻辑和 `tests/e2e/recovery/`，不争抢 N1 配置；冲突交给原模块 owner 串行修复。 |
| `G2` 核心验收 | 合并 `N1`、`R1` 后从干净本地环境启动 | 两类市场跑通；失败与重组后订单余量、预留和链上 fill 一致。汇总 Go 竞态检查、Foundry 用例、前端构建和真实端到端结果。 |
| `D1` / `O1` 交付与可选增强 | `G2` 可重现的基线 | `D1` 记录运行方法、真实验证输出和基准；`O1` 由原 API/撮合 owner 增加 GTD/FAK/FOK，若纳入同一发布再跑对应回归，不阻塞核心交付。 |

## 5. 多 Agent 执行规则

1. **按任务隔离**：协调者从同一基线给每个任务建立独立分支和 Git worktree。运行环境用不同 PostgreSQL 库/Compose 项目、Anvil 端口和测试密钥，避免测试互相清账或占用端口。
2. **共享文件单主**：协调者维护 `spec/`、共享 Go 类型、`backend/go.mod` 和 `go.sum`、数据库 migration 顺序、公共部署配置和 CI。模块 Agent 需要变更时提交提议，由协调者更新基线并通知依赖方；不要在多个分支分别生成同一个 ABI、锁文件或迁移编号。
3. **用产物交接**：Agent 的任务卡包含 ID、基线提交、要读的接口、允许修改的目录、mock 约定、真实验收条件。交付时附变更提交、产物路径、运行命令与实际结果；缺输入明确标 `BLOCKED`，mock 验证标 `MOCK_READY`。
4. **协调者合并**：互不依赖的改动可以独立审查；合并到集成分支时再过对应关口。把跨模块缺陷分派给原 owner，先修一个共享边界再让下游同步，避免多个 Agent 同时补偿同一个接口问题。
