# PredictMarket 后端 v1 接口设计

配套 [AI 全栈开发计划](BUILD_PLAN.md)。首版使用 Go 自研 API、CLOB 和结算 Worker。HTTP/WS 是前端的接口；撮合在 API 进程内运行，不单独对外提供 HTTP；资金和 payout 由合约控制。本接口不与 Polymarket 生产 API 兼容。

## 1. 公共查询

| 接口 | 返回与用途 |
| --- | --- |
| `GET /v1/events` | 市场列表；支持按 `kind`、`status` 筛选和 `cursor` 分页。普通二元事件下有一个子市场，NegRisk 事件下有多个。 |
| `GET /v1/events/{eventId}` | 事件规则、子市场和结果报告进度。NegRisk 返回固定选项顺序、`outcomeIndex` 和 Adapter 链上事件 ID；赢家以已确认的报告为准。 |
| `GET /v1/markets/{marketId}` | 单个二元子市场：`conditionId`、YES/NO token ID、交易状态、闭市时间、tick/份额步长、EIP-712 签名域和链上授权/操作地址。前端据此签名和选择合约。 |
| `GET /v1/books/{conditionId}` | 完整 YES 盘口快照：`bookSeq`、买卖价档与每档数量。NO 盘口由前端镜像，不再读第二个订单簿。首版价档少，前端自行截取显示深度。 |

`eventId`、`marketId` 是应用 ID，不等于 CTF 的 `conditionId`，也不等于 NegRisk Adapter 的链上 `marketId`。首版单链，ERC-1155 token ID、数量、签名整数和序号按约定用十进制字符串传输；地址与 hash 用 `0x` 十六进制，盘口 `tick` 用小整数。

## 2. 钱包会话与交易

| 接口 | 请求与结果 |
| --- | --- |
| `POST /v1/auth/challenge` | 给出 `wallet`、`chainId`，取得绑定钱包、站点和链的一次性 SIWE 消息，含 nonce 和过期时间。 |
| `POST /v1/auth/session` | 给出消息和钱包签名。验证并原子消耗 nonce，建立会话，设置 HttpOnly Cookie。 |
| `DELETE /v1/auth/session` | 注销并撤销会话。 |
| `POST /v1/orders` | 提交 `marketId`、`timeInForce`、EIP-712 `order` 和 `signature`；返回 `orderHash`、排队/成交量和订单状态。首版只支持 GTC，之后在同一接口加入 GTD、FAK、FOK。 |
| `GET /v1/orders/{orderHash}` | 查询自己的订单最新状态，可用于下单超时后的查证。 |
| `DELETE /v1/orders/{orderHash}` | 撤销自己的未匹配余量，返回仍待结算的份额。重复撤单不产生新的影响。 |
| `GET /v1/me/orders` | 自己的订单列表，可按 `conditionId`、开闭状态筛选并以 `cursor` 分页。 |
| `GET /v1/me/fills` | 自己的成交记录，可按 `orderHash` 筛选。返回成交份额、实际价格、结算路径、确认状态及已有的 tx hash。 |
| `GET /v1/me/positions` | 已确认的抵押品和 YES/NO 仓位、软占用以及可赎回状态；不把待上链成交计入已确认余额。 |

**下单约定**

- 会话钱包必须是 `order.maker`，登录签名不能代替 EIP-712 订单签名。订单签名字段为 `salt`、`maker`、`tokenId`、`side`、`makerAmount`、`takerAmount`、`deadline`；`deadline` 是 Unix 秒。`makerAmount` 是最多交付的资产量，`takerAmount` 是按限价至少收到的资产量。
- `marketId` 和 `timeInForce` 是 API 参数。后端从市场配置取 `chainId`、`verifyingContract` 和允许的 token，不接受客户端覆盖验签域。校验价格/份额步长、市场是否开盘、签名有效期、余额和 allowance，再由单写者检查软预留并接纳。
- `orderHash` 由签名数据派生，也是去重键。首次持久化返回 `201`；同 hash、同参数重试返回当前订单 (`200`)，不会再次挂单；同 hash 改提交参数返回 `409 ORDER_HASH_CONFLICT`。网络超时用同一签名重试，不换 salt。
- 下单与撤单用同一命令序列。撤单会记录不再回挂，不能取消已匹配并进入结算流程的份额；该部分仍可能确认或失败。下单/撤单成功是链下命令已持久化，不是链上资金已变动。

**状态和错误**

- 订单开/闭状态和成交状态独立。订单返回 `unmatchedShares`（仍可留簿的未匹配余量）、`pendingShares`、`confirmedShares`、`closedUnfilledShares`；四项合计为签名订单总份额。首版每单仅一个 in-flight 批次，余量可能暂不可被撮合。
- 成交状态为 `MATCHED -> SUBMITTED -> MINED -> CONFIRMED`，确定无法再执行时为 `FAILED`。链重组后按规范链重新投影；状态可以回退，记录 `revision` 仍递增。可花余额和可赎回资格基于已确认的链上状态。
- 错误响应带稳定 `code` 和 `requestId`。典型情况：`401 UNAUTHENTICATED`、`403 WALLET_MISMATCH`、`404 ORDER_NOT_FOUND`（包括非本人订单）、`409 MARKET_NOT_OPEN`、`422 BAD_TICK`、`422 INSUFFICIENT_ALLOWANCE`。部署时写接口校验 Origin，私有资源只按会话钱包取数。

## 3. 实时接口

统一 `GET /v1/ws` 升级 WebSocket。公开连接可订阅盘口；私有订阅使用同站点会话，不接收任意目标钱包参数。

| 订阅主题 | 下发内容 | 恢复方式 |
| --- | --- | --- |
| `book` + `conditionId` | `book.delta` 含 `bookSeq` 和变化价档的最新总量；数量为零表示删除该档。序号按订单簿递增，只推送已提交的变化。 | 订阅成功后先缓存增量，再拉 REST 快照；丢弃不比快照新的消息，连续应用剩余增量。断档则重取快照。 |
| `user` | `order.updated`、`fill.updated`；只发送当前会话钱包的数据，带实体 `revision`。 | 重连后先订阅缓存，再重拉当前订单和成交；按 `revision` 合并，旧消息不能覆盖新状态。 |

## 4. 不做成公开 API 的操作

| 操作 | 首版边界 |
| --- | --- |
| 授权、拆分、合并、NegRisk 转仓、赎回 | 用户用钱包直接发交易。前端做转仓预览并模拟合约调用；后端只返回配置与确认后的结果，不代签。 |
| 建市、提议、挑战、报告结果 | 本地部署/管理脚本和钱包调用报告与注册合约。查询接口展示规则、结果进度和 payout；没有后台直接改判的 `POST /resolve`。 |
| 撮合、批次结算 | Go API 把下单、撤单、过期和结算结果交给内部单写者。订单、预留变化、成交意图与 outbox 同事务提交；Worker 按 `batchId` 处理和对账，通过 `settlement_results` 持久化回传，不直接更新订单。不开放 `/match` 或 `/settle`。 |
| 健康检查、监控 | `GET /healthz`、`GET /readyz` 给部署环境用；`/metrics` 仅内部访问，不是交易接口。 |

## 5. 联调顺序

这是接入真实部署的验收顺序，不阻塞各模块按接口契约和 mock 并行开发。任务划分见 [多 Agent 并行开发计划](AGENT_PLAN.md)。

1. **二元闭环**：市场/事件查询、钱包登录、持仓。先打通二元市场读配置、钱包上链和确认后刷新。
2. **Go CLOB**：订单簿快照、GTC 下单/撤单、订单查询和 WS。验收重复提交只有一张订单、撤单不会撤销待结算份额、断线可重建盘口。
3. **链上结算与 NegRisk**：成交查询、结算进度和 NegRisk 事件查询。两类市场共用交易接口，NegRisk 转仓不新增下单接口；以钱包交易和链上索引验收。

核心闭环后，再加已确认的公开成交历史 `GET /v1/markets/{marketId}/trades`、价格历史和批量撤单。不要为第一版先做一套公开管理 API。
