/**
 * API contract types — mirrors API_DESIGN.md and backend/internal/protocol/types.go.
 * uint256 amounts and shares are decimal strings in 6-decimal minor units;
 * prices are integer ticks in cents (1..99) of a YES share.
 */

export type EventKind = "BINARY" | "NEGRISK";
export type EventStatus = "OPEN" | "CLOSED" | "RESOLVED";
export type TimeInForce = "GTC" | "GTD" | "FAK" | "FOK";

/** Wire side values match backend protocol.Side. */
export const SIDE_BUY = 0;
export const SIDE_SELL = 1;
export type Side = typeof SIDE_BUY | typeof SIDE_SELL;

export interface SigningDomain {
  name: string;
  version: string;
  chainId: number;
  verifyingContract: string;
}

export interface Market {
  marketId: string;
  eventId: string;
  kind: EventKind;
  conditionId: string;
  yesTokenId: string;
  noTokenId: string;
  outcomeIndex: number;
  outcomeLabel: string;
  status: EventStatus;
  closesAt: string;
  tickSize: string;
  sizeStep: string;
  feeRateBps: number;
  feeReceiver: string;
  signingDomain: SigningDomain;
  ctf?: string;
  tradeCollateral?: string;
  positionCollateral?: string;
  negRiskAdapter?: string;
  negRiskOperator?: string;
  umaCtfAdapter?: string;
  oracleQuestionId?: string;
  /** Mid/last YES price in ticks when the backend can quote it; absent before any trading. */
  yesPriceTick?: number;
  resolution?: Resolution;
}

export interface MarketEvent {
  eventId: string;
  kind: EventKind;
  title: string;
  rules: string;
  resolutionSource: string;
  status: EventStatus;
  closesAt: string;
  markets: Market[];
  adapterMarketId?: string;
  totalOutcomes?: number;
  /** NegRisk resolution progress: how many outcome reports are in. */
  reportedOutcomes?: number;
  reportedWinners?: number;
  finalizableAt?: string;
  /** Index of the confirmed winning outcome once finalized. */
  winningOutcomeIndex?: number;
}

export interface EventsPage {
  events: MarketEvent[];
  nextCursor?: string;
}

export interface ChainInfo {
  chainId: number;
  confirmedBlock: string;
  confirmedHash: string;
  confirmedTime: string;
  mockUsd: string;
  optimisticOracle: string;
  voting: string;
}

export interface BookLevel {
  tick: number;
  shares: string;
}

export interface Book {
  conditionId: string;
  bookSeq: string;
  bids: BookLevel[];
  asks: BookLevel[];
}

/** Incremental book change pushed over WS. shares "0" removes the level. */
export interface BookDelta {
  conditionId: string;
  bookSeq: string;
  changes: Array<{ side: "BID" | "ASK"; tick: number; shares: string }>;
}

export interface Order {
  salt: string;
  maker: string;
  tokenId: string;
  side: Side;
  makerAmount: string;
  takerAmount: string;
  deadline: string;
  maxFeeRateBps: number;
}

export interface PlaceOrderRequest {
  marketId: string;
  timeInForce: TimeInForce;
  order: Order;
  signature: string;
}

export type OrderOpenState = "OPEN" | "CLOSED";

export interface OrderStatus {
  orderHash: string;
  marketId: string;
  outcomeLabel: string;
  side: Side;
  timeInForce: TimeInForce;
  yesPriceTick: number;
  totalShares: string;
  unmatchedShares: string;
  pendingShares: string;
  confirmedShares: string;
  closedUnfilledShares: string;
  reservedFeeAmount: string;
  openState: OrderOpenState;
  createdAt: string;
  revision: string;
}

export type FillStatus = "MATCHED" | "SUBMITTED" | "MINED" | "CONFIRMED" | "FAILED";

export interface Fill {
  fillId: string;
  orderHash: string;
  marketId: string;
  outcomeLabel: string;
  side: Side;
  role: "MAKER" | "TAKER";
  shares: string;
  yesPriceTick: number;
  feeAmount: string;
  status: FillStatus;
  txHash?: string;
  revision: string;
  createdAt: string;
}

export interface Position {
  marketId: string;
  eventId: string;
  eventTitle: string;
  outcomeLabel: string;
  yesShares: string;
  noShares: string;
  /** Shares soft-reserved by open orders; not spendable but still yours. */
  reservedYesShares: string;
  reservedNoShares: string;
  redeemable: boolean;
  yesPriceTick?: number;
}

export interface AccountPositions {
  /** Funding account the positions belong to — EOA or smart account, never merged. */
  account: string;
  accountKind: "EOA" | "SMART_ACCOUNT";
  collateral: string;
  reservedCollateral: string;
  positions: Position[];
}

export interface WalletInfo {
  owner: string;
  account: string;
  deployed: boolean;
  nonce: string;
  signingDomain: SigningDomain;
  sponsorshipAvailable: boolean;
  relayers: string[];
}

export interface RelayCall {
  account: string;
  target: string;
  data: string;
  nonce: string;
  deadline: string;
  relayer: string;
  signature: string;
}

export interface RelayResult {
  requestId: string;
  status: "QUEUED" | "SUBMITTED" | "CONFIRMED" | "FAILED";
  txHash?: string;
  reason?: string;
}

export interface AuthChallenge {
  message: string;
  nonce: string;
  expiresAt: string;
}

export interface SessionInfo {
  wallet: string;
  expiresAt: string;
}

export interface ApiError {
  code: string;
  message: string;
  requestId: string;
}

export interface PlaceOrderResult {
  orderHash: string;
  status: OrderStatus;
  matchedShares: string;
  queuedShares: string;
}

/**
 * UMA resolution lifecycle for one binary sub-market, as projected by the
 * backend. TRADING → AWAITING_PROPOSAL once closed; a proposal opens the
 * liveness window (PROPOSED) which a dispute can interrupt; RESOLVED means the
 * adapter has written payouts on-chain and redemptions are real.
 */
export type ResolutionPhase = "TRADING" | "AWAITING_PROPOSAL" | "PROPOSED" | "DISPUTED" | "AWAITING_FINALIZATION" | "RESOLVED";

export interface Resolution {
  phase: ResolutionPhase;
  /** Outcome of the pending proposal while PROPOSED/DISPUTED. */
  proposedOutcome?: "YES" | "NO" | "UNKNOWN";
  /** Final outcome once RESOLVED. */
  winningOutcome?: "YES" | "NO";
  /** End of the optimistic liveness window while PROPOSED. */
  livenessEndsAt?: string;
  /** Confirmed payout weights, not cash amounts. */
  yesPayout?: string;
  noPayout?: string;
  denominator?: string;
  paused?: boolean;
}
