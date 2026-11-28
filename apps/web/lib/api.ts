import type {
  AccountPositions,
  AuthChallenge,
  Book,
  BookDelta,
  EventKind,
  EventsPage,
  Fill,
  Market,
  MarketEvent,
  OrderStatus,
  PlaceOrderRequest,
  PlaceOrderResult,
  SessionInfo,
  TimeInForce,
  WalletInfo,
} from "./types";

/**
 * Frontend API boundary. Two implementations exist:
 *  - HttpApiClient talks to the Go API (REST + /v1/ws), per API_DESIGN.md
 *  - MockApiClient simulates the same contract in-browser for UI development
 * The Go API writer is still being integrated; components only depend on this interface.
 */
export interface ApiClient {
  listEvents(filter?: { kind?: EventKind; status?: string; cursor?: string }): Promise<EventsPage>;
  getEvent(eventId: string): Promise<MarketEvent>;
  getMarket(marketId: string): Promise<Market>;
  getBook(conditionId: string): Promise<Book>;

  challenge(wallet: string, chainId: number): Promise<AuthChallenge>;
  createSession(message: string, signature: string): Promise<SessionInfo>;
  endSession(): Promise<void>;
  session(): Promise<SessionInfo | null>;

  placeOrder(req: PlaceOrderRequest): Promise<PlaceOrderResult>;
  getOrder(orderHash: string): Promise<OrderStatus>;
  cancelOrder(orderHash: string): Promise<{ pendingShares: string }>;
  listOrders(filter?: { marketId?: string; openOnly?: boolean }): Promise<OrderStatus[]>;
  listFills(filter?: { orderHash?: string }): Promise<Fill[]>;
  positions(): Promise<AccountPositions[]>;
  walletInfo(): Promise<WalletInfo>;

  /**
   * Subscribe to incremental book updates. Returns an unsubscribe function.
   * Contract (API_DESIGN.md §3): buffer deltas, refetch snapshot, drop anything
   * not newer than the snapshot, apply the rest in sequence.
   */
  subscribeBook(conditionId: string, onDelta: (delta: BookDelta) => void, onResync?: () => void): () => void;
  subscribeUser(onEvent: (ev: { kind: "order.updated" | "fill.updated"; revision: string }) => void): () => void;
}

export class ApiRequestError extends Error {
  constructor(
    public code: string,
    message: string,
    public status: number,
    public requestId?: string,
  ) {
    super(message);
    this.name = "ApiRequestError";
  }
}

const DEFAULT_BASE = "http://127.0.0.1:8080";

async function parseError(res: Response): Promise<never> {
  let code = "UNKNOWN";
  let message = res.statusText;
  let requestId: string | undefined;
  try {
    const body = await res.json();
    if (body?.code) code = body.code;
    if (body?.message) message = body.message;
    if (body?.requestId) requestId = body.requestId;
  } catch {
    /* non-JSON error body — keep defaults */
  }
  throw new ApiRequestError(code, message, res.status, requestId);
}

export class HttpApiClient implements ApiClient {
  constructor(private base: string = DEFAULT_BASE) {}

  private async req<T>(path: string, init?: RequestInit): Promise<T> {
    const res = await fetch(`${this.base}${path}`, {
      ...init,
      credentials: "include",
      headers: { "content-type": "application/json", ...init?.headers },
    });
    if (!res.ok) return parseError(res);
    return res.json() as Promise<T>;
  }

  listEvents(filter: { kind?: EventKind; status?: string; cursor?: string } = {}) {
    const q = new URLSearchParams();
    if (filter.kind) q.set("kind", filter.kind);
    if (filter.status) q.set("status", filter.status);
    if (filter.cursor) q.set("cursor", filter.cursor);
    const suffix = q.size ? `?${q}` : "";
    return this.req<EventsPage>(`/v1/events${suffix}`);
  }
  getEvent(eventId: string) {
    return this.req<MarketEvent>(`/v1/events/${eventId}`);
  }
  getMarket(marketId: string) {
    return this.req<Market>(`/v1/markets/${marketId}`);
  }
  getBook(conditionId: string) {
    return this.req<Book>(`/v1/books/${conditionId}`);
  }

  challenge(wallet: string, chainId: number) {
    return this.req<AuthChallenge>(`/v1/auth/challenge`, {
      method: "POST",
      body: JSON.stringify({ wallet, chainId }),
    });
  }
  createSession(message: string, signature: string) {
    return this.req<SessionInfo>(`/v1/auth/session`, {
      method: "POST",
      body: JSON.stringify({ message, signature }),
    });
  }
  async endSession() {
    await this.req(`/v1/auth/session`, { method: "DELETE" });
  }
  async session() {
    try {
      return await this.req<SessionInfo>(`/v1/auth/session`);
    } catch (e) {
      if (e instanceof ApiRequestError && e.status === 401) return null;
      throw e;
    }
  }

  placeOrder(reqBody: PlaceOrderRequest) {
    return this.req<PlaceOrderResult>(`/v1/orders`, {
      method: "POST",
      body: JSON.stringify(reqBody),
    });
  }
  getOrder(orderHash: string) {
    return this.req<OrderStatus>(`/v1/orders/${orderHash}`);
  }
  cancelOrder(orderHash: string) {
    return this.req<{ pendingShares: string }>(`/v1/orders/${orderHash}`, { method: "DELETE" });
  }
  listOrders(filter: { marketId?: string; openOnly?: boolean } = {}) {
    const q = new URLSearchParams();
    if (filter.marketId) q.set("marketId", filter.marketId);
    if (filter.openOnly) q.set("open", "true");
    const suffix = q.size ? `?${q}` : "";
    return this.req<OrderStatus[]>(`/v1/me/orders${suffix}`);
  }
  listFills(filter: { orderHash?: string } = {}) {
    const q = new URLSearchParams();
    if (filter.orderHash) q.set("orderHash", filter.orderHash);
    const suffix = q.size ? `?${q}` : "";
    return this.req<Fill[]>(`/v1/me/fills${suffix}`);
  }
  positions() {
    return this.req<AccountPositions[]>(`/v1/me/positions`);
  }
  walletInfo() {
    return this.req<WalletInfo>(`/v1/me/wallet`);
  }

  subscribeBook(conditionId: string, onDelta: (delta: BookDelta) => void, onResync?: () => void) {
    const wsBase = this.base.replace(/^http/, "ws");
    const ws = new WebSocket(`${wsBase}/v1/ws`);
    ws.onopen = () => {
      ws.send(JSON.stringify({ op: "subscribe", topic: "book", conditionId }));
    };
    ws.onmessage = (ev) => {
      try {
        const msg = JSON.parse(ev.data);
        if (msg.topic === "book" && msg.conditionId === conditionId) {
          onDelta({ conditionId, bookSeq: msg.bookSeq, changes: msg.changes });
        }
      } catch {
        /* malformed frame — ignore */
      }
    };
    ws.onclose = () => onResync?.();
    return () => ws.close();
  }

  subscribeUser(onEvent: (ev: { kind: "order.updated" | "fill.updated"; revision: string }) => void) {
    const wsBase = this.base.replace(/^http/, "ws");
    const ws = new WebSocket(`${wsBase}/v1/ws`);
    ws.onopen = () => {
      ws.send(JSON.stringify({ op: "subscribe", topic: "user" }));
    };
    ws.onmessage = (ev) => {
      try {
        const msg = JSON.parse(ev.data);
        if (msg.topic === "user") onEvent({ kind: msg.kind, revision: msg.revision });
      } catch {
        /* malformed frame — ignore */
      }
    };
    return () => ws.close();
  }
}

export type { TimeInForce };
