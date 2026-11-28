import type { ApiClient } from "./api";
import { ApiRequestError } from "./api";
import { MOCK_EVENTS } from "./mock-data";
import type {
  AccountPositions,
  AuthChallenge,
  Book,
  BookDelta,
  EventsPage,
  Fill,
  Market,
  MarketEvent,
  OrderStatus,
  Resolution,
  PlaceOrderRequest,
  PlaceOrderResult,
  SessionInfo,
  WalletInfo,
} from "./types";
import { SIDE_BUY } from "./types";

/**
 * In-browser mock of the Go API. Implements the same contract so the UI can be
 * developed and reviewed while the API writer is integrated. Books random-walk
 * and push deltas; fills advance through the real settlement lifecycle so the
 * MATCHED → SUBMITTED → MINED → CONFIRMED UX is exercisable end to end.
 */

const units = (shares: number) => BigInt(Math.round(shares * 100)) * 10_000n;
const unitsStr = (shares: number) => units(shares).toString();

function hexish(len: number): string {
  const bytes = new Uint8Array(len / 2);
  crypto.getRandomValues(bytes);
  return "0x" + Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");
}

interface MockBookState {
  book: Book;
  mid: number;
  timer: ReturnType<typeof setInterval> | null;
  subs: Set<(d: BookDelta) => void>;
}

interface MockState {
  sessionWallet: string | null;
  books: Map<string, MockBookState>;
  orders: Map<string, OrderStatus & { outcome: "YES" | "NO" }>;
  fills: Fill[];
  userSubs: Set<(ev: { kind: "order.updated" | "fill.updated"; revision: string }) => void>;
  /** Stateful collateral and share balances so split/merge/redeem actually move positions. */
  collateral: bigint;
  sharePositions: Map<string, { yes: bigint; no: bigint }>;
  resolutions: Map<string, Resolution>;
}

const state: MockState = {
  sessionWallet: null,
  books: new Map(),
  orders: new Map(),
  fills: [],
  userSubs: new Set(),
  collateral: units(250),
  sharePositions: new Map([
    ["btc150k-yes", { yes: units(10), no: units(4) }],
    ["artemis-yes", { yes: units(8), no: 0n }],
    ["fivetrillion-nvda", { yes: 0n, no: units(6) }],
  ]),
  resolutions: new Map(),
};

/** Resolution state for a market, lazily seeded from its trading status. */
export function resolutionFor(market: Market): Resolution {
  const existing = state.resolutions.get(market.marketId);
  if (existing) return existing;
  const seeded: Resolution =
    market.status === "OPEN"
      ? { phase: "TRADING" }
      : market.status === "RESOLVED"
        ? { phase: "RESOLVED", winningOutcome: "YES" }
        : { phase: "AWAITING_PROPOSAL" };
  state.resolutions.set(market.marketId, seeded);
  return seeded;
}

function positionFor(marketId: string): { yes: bigint; no: bigint } {
  let p = state.sharePositions.get(marketId);
  if (!p) {
    p = { yes: 0n, no: 0n };
    state.sharePositions.set(marketId, p);
  }
  return p;
}

/**
 * Collateral/position mutations behind the position-ops module. They mirror
 * the on-chain CTF semantics: split locks collateral 1:1:1 into YES+NO pairs,
 * merge burns pairs back to collateral, redeem pays winning shares $1 each.
 */
export function mockSplit(market: Market, collateralUnits: bigint): void {
  if (collateralUnits <= 0n) throw new Error("split amount must be positive");
  if (state.collateral < collateralUnits) throw new Error("insufficient collateral");
  state.collateral -= collateralUnits;
  const p = positionFor(market.marketId);
  p.yes += collateralUnits;
  p.no += collateralUnits;
}

export function mockMerge(market: Market, shareUnits: bigint): void {
  const p = positionFor(market.marketId);
  if (shareUnits <= 0n) throw new Error("merge amount must be positive");
  if (p.yes < shareUnits || p.no < shareUnits) throw new Error("need equal YES and NO shares to merge");
  p.yes -= shareUnits;
  p.no -= shareUnits;
  state.collateral += shareUnits;
}

export function mockRedeemableShares(market: Market): bigint {
  const resolution = resolutionFor(market);
  if (resolution.phase !== "RESOLVED" || !resolution.winningOutcome) return 0n;
  const p = positionFor(market.marketId);
  return resolution.winningOutcome === "YES" ? p.yes : p.no;
}

export function mockRedeem(market: Market): bigint {
  const resolution = resolutionFor(market);
  if (resolution.phase !== "RESOLVED") throw new Error("market is not resolved yet");
  const p = positionFor(market.marketId);
  const winning = resolution.winningOutcome === "YES" ? p.yes : p.no;
  const losing = resolution.winningOutcome === "YES" ? p.no : p.yes;
  if (winning === 0n && losing === 0n) throw new Error("no shares to redeem");
  state.collateral += winning;
  if (resolution.winningOutcome === "YES") {
    p.yes = 0n;
    p.no = 0n;
  } else {
    p.yes = 0n;
    p.no = 0n;
  }
  return winning;
}

/** Demo liveness is two minutes — long enough to feel the window, short enough to finish a demo. */
const MOCK_LIVENESS_MS = 120_000;

export function mockPropose(market: Market, outcome: "YES" | "NO"): void {
  const resolution = resolutionFor(market);
  if (resolution.phase !== "AWAITING_PROPOSAL") throw new Error(`cannot propose while ${resolution.phase}`);
  state.resolutions.set(market.marketId, {
    phase: "PROPOSED",
    proposedOutcome: outcome,
    livenessEndsAt: new Date(Date.now() + MOCK_LIVENESS_MS).toISOString(),
  });
}

export function mockDispute(market: Market): void {
  const resolution = resolutionFor(market);
  if (resolution.phase !== "PROPOSED") throw new Error("nothing to dispute");
  // real flow escalates to the DVM vote; the demo reopens the request instead
  state.resolutions.set(market.marketId, { phase: "AWAITING_PROPOSAL" });
}

export function mockResolve(market: Market): void {
  const resolution = resolutionFor(market);
  if (resolution.phase !== "PROPOSED") throw new Error("no proposal to resolve");
  const outcome = resolution.proposedOutcome;
  if (outcome !== "YES" && outcome !== "NO") throw new Error("no supported outcome to resolve");
  if (resolution.livenessEndsAt && Date.parse(resolution.livenessEndsAt) > Date.now()) {
    throw new Error("liveness window still open");
  }
  state.resolutions.set(market.marketId, {
    phase: "RESOLVED",
    winningOutcome: outcome,
  });
}

function latency(ms = 120): Promise<void> {
  return new Promise((r) => setTimeout(r, ms));
}

function buildBook(conditionId: string, mid: number): Book {
  const bids = [];
  const asks = [];
  for (let i = 1; i <= 7; i++) {
    const bidTick = mid - i;
    const askTick = mid + i;
    if (bidTick >= 1) bids.push({ tick: bidTick, shares: unitsStr(8 + Math.random() * 160) });
    if (askTick <= 99) asks.push({ tick: askTick, shares: unitsStr(8 + Math.random() * 160) });
  }
  return { conditionId, bookSeq: "1", bids, asks };
}

function bookStateFor(market: Market): MockBookState {
  let s = state.books.get(market.conditionId);
  if (!s) {
    s = {
      book: buildBook(market.conditionId, market.yesPriceTick ?? 50),
      mid: market.yesPriceTick ?? 50,
      timer: null,
      subs: new Set(),
    };
    state.books.set(market.conditionId, s);
  }
  return s;
}

function randomWalk(s: MockBookState) {
  const book = s.book;
  const side = Math.random() < 0.5 ? "BID" : "ASK";
  const levels = side === "BID" ? book.bids : book.asks;
  if (levels.length === 0) return;
  const idx = Math.floor(Math.random() * levels.length);
  const level = levels[idx];
  const current = BigInt(level.shares);
  const deltaShares = (Math.random() - 0.42) * 24;
  let next = current + units(deltaShares);
  if (next < 0n) next = 0n;
  if (next > units(240)) next = units(240);
  level.shares = next.toString();
  book.bookSeq = (BigInt(book.bookSeq) + 1n).toString();
  const msg: BookDelta = {
    conditionId: book.conditionId,
    bookSeq: book.bookSeq,
    changes: [{ side, tick: level.tick, shares: level.shares }],
  };
  for (const cb of s.subs) cb(msg);
}

function findMarket(marketId: string): Market | undefined {
  for (const e of MOCK_EVENTS) {
    const m = e.markets.find((x) => x.marketId === marketId);
    if (m) return m;
  }
  return undefined;
}

function requireSession(): string {
  if (!state.sessionWallet) throw new ApiRequestError("UNAUTHENTICATED", "session required", 401);
  return state.sessionWallet;
}

function marketView(market: Market): Market {
  const resolution = resolutionFor(market);
  return {
    ...market,
    status: resolution.phase === "RESOLVED" ? "RESOLVED" : market.status,
    resolution,
    yesPriceTick: bookStateFor(market).mid,
  };
}

function eventView(event: MarketEvent): MarketEvent {
  const markets = event.markets.map(marketView);
  const status = markets.every((m) => m.status === "RESOLVED") ? "RESOLVED" : event.status;
  return { ...event, status, markets };
}

export class MockApiClient implements ApiClient {
  async chainInfo() {
    return null;
  }
  async listEvents(filter?: { kind?: string; status?: string }): Promise<EventsPage> {
    await latency();
    let events = MOCK_EVENTS.map(eventView);
    if (filter?.kind) events = events.filter((e) => e.kind === filter.kind);
    if (filter?.status) events = events.filter((e) => e.status === filter.status);
    return { events };
  }

  async getEvent(eventId: string): Promise<MarketEvent> {
    await latency(80);
    const e = MOCK_EVENTS.find((x) => x.eventId === eventId);
    if (!e) throw new ApiRequestError("EVENT_NOT_FOUND", "no such event", 404);
    return eventView(e);
  }

  async getMarket(marketId: string): Promise<Market> {
    await latency(60);
    const m = findMarket(marketId);
    if (!m) throw new ApiRequestError("MARKET_NOT_FOUND", "no such market", 404);
    return marketView(m);
  }

  async getBook(conditionId: string): Promise<Book> {
    await latency(60);
    const m = MOCK_EVENTS.flatMap((e) => e.markets).find((x) => x.conditionId === conditionId);
    if (!m) throw new ApiRequestError("BOOK_NOT_FOUND", "no such book", 404);
    const s = bookStateFor(m);
    return {
      conditionId,
      bookSeq: s.book.bookSeq,
      bids: s.book.bids.map((l) => ({ ...l })),
      asks: s.book.asks.map((l) => ({ ...l })),
    };
  }

  async challenge(wallet: string, chainId: number): Promise<AuthChallenge> {
    await latency(80);
    const nonce = hexish(16).slice(2);
    const message = [
      `localhost wants you to sign in with your Ethereum account:`,
      wallet,
      ``,
      `Sign in to PredictMarket (local dev).`,
      ``,
      `URI: http://localhost:3000`,
      `Version: 1`,
      `Chain ID: ${chainId}`,
      `Nonce: ${nonce}`,
      `Issued At: ${new Date().toISOString()}`,
    ].join("\n");
    return { message, nonce, expiresAt: new Date(Date.now() + 300_000).toISOString() };
  }

  async createSession(_message: string, _signature: string): Promise<SessionInfo> {
    await latency(100);
    const walletMatch = _message.match(/0x[a-fA-F0-9]{40}/);
    state.sessionWallet = walletMatch ? walletMatch[0] : "0x0000000000000000000000000000000000000001";
    return { wallet: state.sessionWallet, expiresAt: new Date(Date.now() + 86_400_000).toISOString() };
  }

  async endSession(): Promise<void> {
    state.sessionWallet = null;
  }

  async session(): Promise<SessionInfo | null> {
    if (!state.sessionWallet) return null;
    return { wallet: state.sessionWallet, expiresAt: new Date(Date.now() + 86_400_000).toISOString() };
  }

  async placeOrder(req: PlaceOrderRequest): Promise<PlaceOrderResult> {
    requireSession();
    await latency(180);
    const market = findMarket(req.marketId);
    if (!market) throw new ApiRequestError("MARKET_NOT_FOUND", "no such market", 404);
    const s = bookStateFor(market);
    const isYes = req.order.tokenId === market.yesTokenId;
    const outcome = isYes ? ("YES" as const) : ("NO" as const);
    // BUY orders want shares (takerAmount); SELL orders offer shares (makerAmount)
    const sharesUnits = BigInt(req.order.side === SIDE_BUY ? req.order.takerAmount : req.order.makerAmount);
    const quoteUnits = BigInt(req.order.makerAmount);
    const tick =
      req.order.side === SIDE_BUY
        ? Number((quoteUnits * 100n) / (sharesUnits === 0n ? 1n : sharesUnits))
        : Number((BigInt(req.order.takerAmount) * 100n) / (sharesUnits === 0n ? 1n : sharesUnits));
    const yesTick = outcome === "YES" ? tick : 100 - tick;

    const orderHash = hexish(64);
    const now = new Date().toISOString();
    const status: OrderStatus & { outcome: "YES" | "NO" } = {
      orderHash,
      marketId: req.marketId,
      outcomeLabel: market.outcomeLabel,
      side: req.order.side,
      timeInForce: req.timeInForce,
      yesPriceTick: yesTick,
      totalShares: sharesUnits.toString(),
      unmatchedShares: sharesUnits.toString(),
      pendingShares: "0",
      confirmedShares: "0",
      closedUnfilledShares: "0",
      reservedFeeAmount: "0",
      openState: "OPEN",
      createdAt: now,
      revision: "1",
      outcome,
    };

    // naive crossing simulation: a buy at/above best ask (in its own token coords) fills immediately
    const bestAsk = s.book.asks[0];
    const bestBid = s.book.bids[0];
    let matched = 0n;
    if (req.order.side === SIDE_BUY && outcome === "YES" && bestAsk && yesTick >= bestAsk.tick) {
      matched = sharesUnits < BigInt(bestAsk.shares) ? sharesUnits : BigInt(bestAsk.shares);
    }
    if (matched > 0n) {
      status.unmatchedShares = (sharesUnits - matched).toString();
      status.pendingShares = matched.toString();
      const fill: Fill = {
        fillId: hexish(16),
        orderHash,
        marketId: req.marketId,
        outcomeLabel: market.outcomeLabel,
        side: req.order.side,
        role: "TAKER",
        shares: matched.toString(),
        yesPriceTick: bestAsk!.tick,
        feeAmount: ((matched * BigInt(market.feeRateBps) * BigInt(bestAsk!.tick) * BigInt(100 - bestAsk!.tick)) / 100_000_000n).toString(),
        status: "MATCHED",
        revision: "1",
        createdAt: now,
      };
      state.fills.unshift(fill);
      const stages: Fill["status"][] = ["SUBMITTED", "MINED", "CONFIRMED"];
      stages.forEach((stage, i) => {
        setTimeout(() => {
          fill.status = stage;
          fill.revision = (i + 2).toString();
          if (stage === "MINED") fill.txHash = hexish(64);
          if (stage === "CONFIRMED") {
            status.confirmedShares = (BigInt(status.confirmedShares) + matched).toString();
            status.pendingShares = "0";
            status.revision = (BigInt(status.revision) + 1n).toString();
          }
          for (const cb of state.userSubs) cb({ kind: "fill.updated", revision: fill.revision });
        }, 2200 * (i + 1));
      });
    }

    state.orders.set(orderHash, status);
    for (const cb of state.userSubs) cb({ kind: "order.updated", revision: "1" });
    return {
      orderHash,
      status,
      matchedShares: matched.toString(),
      queuedShares: (sharesUnits - matched).toString(),
    };
  }

  async getOrder(orderHash: string): Promise<OrderStatus> {
    requireSession();
    const o = state.orders.get(orderHash);
    if (!o) throw new ApiRequestError("ORDER_NOT_FOUND", "no such order", 404);
    return { ...o };
  }

  async cancelOrder(orderHash: string): Promise<{ pendingShares: string }> {
    requireSession();
    await latency(120);
    const o = state.orders.get(orderHash);
    if (!o) throw new ApiRequestError("ORDER_NOT_FOUND", "no such order", 404);
    o.closedUnfilledShares = (BigInt(o.closedUnfilledShares) + BigInt(o.unmatchedShares)).toString();
    o.unmatchedShares = "0";
    o.openState = BigInt(o.pendingShares) > 0n || BigInt(o.confirmedShares) > 0n ? o.openState : "CLOSED";
    if (o.unmatchedShares === "0" && o.pendingShares === "0") o.openState = "CLOSED";
    o.revision = (BigInt(o.revision) + 1n).toString();
    for (const cb of state.userSubs) cb({ kind: "order.updated", revision: o.revision });
    return { pendingShares: o.pendingShares };
  }

  async listOrders(filter?: { marketId?: string; openOnly?: boolean }): Promise<OrderStatus[]> {
    requireSession();
    await latency(80);
    let out = [...state.orders.values()].map((o) => ({ ...o }));
    if (filter?.marketId) out = out.filter((o) => o.marketId === filter.marketId);
    if (filter?.openOnly) out = out.filter((o) => o.openState === "OPEN");
    return out.sort((a, b) => b.createdAt.localeCompare(a.createdAt));
  }

  async listFills(): Promise<Fill[]> {
    requireSession();
    await latency(80);
    return state.fills.map((f) => ({ ...f }));
  }

  async positions(): Promise<AccountPositions[]> {
    requireSession();
    await latency(80);
    const positions = [];
    for (const event of MOCK_EVENTS) {
      for (const market of event.markets) {
        const p = positionFor(market.marketId);
        if (p.yes === 0n && p.no === 0n) continue;
        positions.push({
          marketId: market.marketId,
          eventId: event.eventId,
          eventTitle: event.title,
          outcomeLabel: market.outcomeLabel,
          yesShares: p.yes.toString(),
          noShares: p.no.toString(),
          reservedYesShares: "0",
          reservedNoShares: "0",
          redeemable: mockRedeemableShares(market) > 0n,
          yesPriceTick: market.yesPriceTick,
        });
      }
    }
    return [
      {
        account: state.sessionWallet!,
        accountKind: "EOA",
        collateral: state.collateral.toString(),
        reservedCollateral: units(12).toString(),
        positions,
      },
    ];
  }

  async walletInfo(): Promise<WalletInfo> {
    requireSession();
    const account = "0x" + "ab12".repeat(10);
    return {
      owner: state.sessionWallet!,
      account,
      deployed: false,
      nonce: "0",
      signingDomain: { name: "PredictMarket Smart Account", version: "1", chainId: 31337, verifyingContract: account },
      sponsorshipAvailable: false,
      relayers: [],
    };
  }

  async relayDeploy(): Promise<never> {
    throw new Error("Sponsorship is unavailable in demo mode");
  }
  async relayCall(): Promise<never> {
    throw new Error("Sponsorship is unavailable in demo mode");
  }
  async relayStatus(): Promise<never> {
    throw new Error("Sponsorship is unavailable in demo mode");
  }

  subscribeBook(conditionId: string, { onDelta, onReady }: import("./api").BookStream): () => void {
    const m = MOCK_EVENTS.flatMap((e) => e.markets).find((x) => x.conditionId === conditionId);
    if (!m) return () => {};
    const s = bookStateFor(m);
    s.subs.add(onDelta);
    onReady();
    if (!s.timer) {
      s.timer = setInterval(() => randomWalk(s), 1600 + Math.random() * 1200);
    }
    return () => {
      s.subs.delete(onDelta);
      if (s.subs.size === 0 && s.timer) {
        clearInterval(s.timer);
        s.timer = null;
      }
    };
  }

  subscribeUser({ onUpdate, onReady }: import("./api").UserStream): () => void {
    state.userSubs.add(onUpdate);
    onReady();
    return () => state.userSubs.delete(onUpdate);
  }
}
