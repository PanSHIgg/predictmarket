import type {
  AccountPositions,
  AuthChallenge,
  Book,
  BookDelta,
  ChainInfo,
  EventKind,
  EventsPage,
  Fill,
  Market,
  MarketEvent,
  OrderStatus,
  PlaceOrderRequest,
  PlaceOrderResult,
  RelayCall,
  RelayResult,
  SessionInfo,
  TimeInForce,
  WalletInfo,
} from "./types";

/**
 * Frontend API boundary. Two implementations exist:
 *  - HttpApiClient talks to the Go API (REST + /v1/ws), per API_DESIGN.md
 *  - MockApiClient simulates the same contract in-browser for UI development
 */
export interface ApiClient {
  chainInfo(): Promise<ChainInfo | null>;
  listEvents(filter?: { kind?: EventKind; status?: string; cursor?: string }): Promise<EventsPage>;
  getEvent(eventId: string): Promise<MarketEvent>;
  getMarket(marketId: string): Promise<Market>;
  getBook(conditionId: string, signal?: AbortSignal): Promise<Book>;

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
  relayDeploy(): Promise<RelayResult>;
  relayCall(call: RelayCall): Promise<RelayResult>;
  relayStatus(requestId: string): Promise<RelayResult>;

  /**
   * Subscribe to incremental book updates. Returns an unsubscribe function.
   * Contract (API_DESIGN.md §3): buffer deltas, refetch snapshot, drop anything
   * not newer than the snapshot, apply the rest in sequence.
   */
  subscribeBook(conditionId: string, handlers: BookStream): () => void;
  subscribeUser(handlers: UserStream): () => void;
}

export interface BookStream {
  onDelta: (delta: BookDelta) => void;
  onReady: () => void;
  onDisconnect: () => void;
}

export interface UserStream {
  onUpdate: () => void;
  onReady: () => void;
  onSessionEnded: () => void;
}

type StreamFrame = Partial<BookDelta> & {
  topic?: string;
  subscription?: string;
  kind?: string;
  code?: string;
};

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
  private base: string;
  constructor(base = DEFAULT_BASE) {
    this.base = base.replace(/\/+$/, "");
  }

  private async req<T>(path: string, init?: RequestInit): Promise<T> {
    const res = await fetch(`${this.base}${path}`, {
      ...init,
      credentials: "include",
      cache: "no-store",
      headers: init?.body ? { "content-type": "application/json" } : undefined,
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
  chainInfo() {
    return this.req<ChainInfo>("/v1/chain");
  }
  getEvent(eventId: string) {
    return this.req<MarketEvent>(`/v1/events/${encodeURIComponent(eventId)}`);
  }
  getMarket(marketId: string) {
    return this.req<Market>(`/v1/markets/${encodeURIComponent(marketId)}`);
  }
  getBook(conditionId: string, signal?: AbortSignal) {
    return this.req<Book>(`/v1/books/${encodeURIComponent(conditionId)}`, { signal });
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
  relayDeploy() {
    return this.req<RelayResult>("/v1/relay/deploy", { method: "POST", body: "{}" });
  }
  relayCall(call: RelayCall) {
    return this.req<RelayResult>("/v1/relay/transactions", { method: "POST", body: JSON.stringify(call) });
  }
  relayStatus(requestId: string) {
    return this.req<RelayResult>(`/v1/relay/transactions/${encodeURIComponent(requestId)}`);
  }

  subscribeBook(conditionId: string, handlers: BookStream) {
    return this.stream("book", conditionId.toLowerCase(), handlers.onReady, (msg) => {
      if (msg.kind === "book.delta" && msg.conditionId?.toLowerCase() === conditionId.toLowerCase() &&
          typeof msg.bookSeq === "string" && /^\d+$/.test(msg.bookSeq) && Array.isArray(msg.changes)) {
        handlers.onDelta({ conditionId, bookSeq: msg.bookSeq, changes: msg.changes });
      }
    }, handlers.onDisconnect);
  }

  subscribeUser(handlers: UserStream) {
    return this.stream("user", undefined, handlers.onReady, (msg) => {
      if (msg.kind === "order.updated" || msg.kind === "fill.updated") handlers.onUpdate();
    }, undefined, handlers.onSessionEnded);
  }

  private stream(
    topic: "book" | "user",
    conditionId: string | undefined,
    onReady: () => void,
    onData: (frame: StreamFrame) => void,
    onDisconnect?: () => void,
    onSessionEnded?: () => void,
  ) {
    let socket: WebSocket;
    let stopped = false;
    let backoff = 250;
    let retry: ReturnType<typeof setTimeout> | undefined;
    let handshake: ReturnType<typeof setTimeout> | undefined;
    const stop = () => {
      stopped = true;
      clearTimeout(retry);
      clearTimeout(handshake);
      socket.close();
    };
    const connect = () => {
      const ws = new WebSocket(`${this.base.replace(/^http/, "ws")}/v1/ws`);
      socket = ws;
      let acknowledged = false;
      handshake = setTimeout(() => ws.close(), 8_000);
      ws.onopen = () => ws.send(JSON.stringify({ op: "subscribe", topic, conditionId }));
      ws.onmessage = ({ data }) => {
        if (stopped || socket !== ws) return;
        let msg: StreamFrame;
        try {
          msg = JSON.parse(data);
        } catch {
          return;
        }
        if (!msg || typeof msg !== "object") return;
        if (topic === "user" && msg.kind === "error" && msg.code === "UNAUTHENTICATED") {
          stop();
          onSessionEnded?.();
        } else if (!acknowledged && msg.kind === "subscribed" && msg.subscription === topic &&
            (topic === "user" || msg.conditionId?.toLowerCase() === conditionId)) {
          clearTimeout(handshake);
          acknowledged = true;
          backoff = 250;
          onReady();
        } else if (acknowledged && msg.topic === topic) {
          onData(msg);
        }
      };
      ws.onclose = ({ code }) => {
        if (stopped || socket !== ws) return;
        clearTimeout(handshake);
        if (topic === "user" && code === 1008) {
          stop();
          onSessionEnded?.();
          return;
        }
        if (acknowledged) onDisconnect?.();
        retry = setTimeout(connect, backoff);
        backoff = Math.min(backoff * 2, 8_000);
      };
    };
    connect();
    return stop;
  }
}

export type { TimeInForce };
