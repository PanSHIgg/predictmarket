"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import { getApiClient } from "@/lib/client";
import type { Book, BookDelta } from "@/lib/types";
import { formatShares, formatTick } from "@/lib/format";
import { SegmentedControl } from "./ui";

/**
 * YES-normalized order book with front-end NO mirroring (API_DESIGN.md §1:
 * the NO book is never read separately). Live updates follow the documented
 * recovery contract: buffer deltas, fetch the snapshot, drop anything not
 * newer, apply the rest in sequence, resync on gaps.
 */

type Levels = Map<number, bigint>;
type Level = [tick: number, shares: bigint, cumulative: bigint];

const VISIBLE_LEVELS = 5;
const levelLayout = "grid h-8 grid-cols-[64px_minmax(0,1fr)_minmax(0,1fr)] items-center gap-x-3 px-2";

interface BookState {
  seq: bigint;
  bids: Levels;
  asks: Levels;
}

type BookStatus = "Syncing" | "Live" | "Snapshot" | "Unavailable";

function applyDelta(state: BookState, delta: BookDelta): BookState {
  const bids: Levels = new Map(state.bids);
  const asks: Levels = new Map(state.asks);
  for (const c of delta.changes) {
    const target = c.side === "BID" ? bids : asks;
    const shares = BigInt(c.shares);
    if (shares === 0n) target.delete(c.tick);
    else target.set(c.tick, shares);
  }
  return { seq: BigInt(delta.bookSeq), bids, asks };
}

function fromSnapshot(book: Book): BookState {
  return {
    seq: BigInt(book.bookSeq),
    bids: new Map(book.bids.map((l) => [l.tick, BigInt(l.shares)])),
    asks: new Map(book.asks.map((l) => [l.tick, BigInt(l.shares)])),
  };
}

export function useBook(conditionId: string | undefined) {
  const [feed, setFeed] = useState<{ id: string; book: BookState | null; status: BookStatus }>();

  useEffect(() => {
    if (!conditionId) return;
    const id = conditionId;
    const api = getApiClient();
    let subscribed = false;
    let current: BookState | null = null;
    let buffer: BookDelta[] = [];
    let request: AbortController | undefined;
    let retry: ReturnType<typeof setTimeout> | undefined;
    let stopped = false;
    const publish = (status: BookStatus) => setFeed({ id, book: current, status });

    async function snapshot() {
      request?.abort();
      clearTimeout(retry);
      const fetch = new AbortController();
      request = fetch;
      publish("Syncing");
      try {
        let next = fromSnapshot(await api.getBook(id, fetch.signal));
        if (fetch.signal.aborted) return;
        const pending = buffer;
        buffer = [];
        for (const delta of pending) {
          const seq = BigInt(delta.bookSeq);
          if (seq <= next.seq) continue;
          if (seq !== next.seq + 1n) {
            retry = setTimeout(snapshot, 300);
            return;
          }
          next = applyDelta(next, delta);
        }
        current = next;
        request = undefined;
        publish(subscribed ? "Live" : "Snapshot");
      } catch {
        if (fetch.signal.aborted || stopped) return;
        publish("Unavailable");
        retry = setTimeout(snapshot, 1_500);
      }
    }

    const unsubscribe = api.subscribeBook(id, {
      onReady: () => {
        subscribed = true;
        buffer = [];
        void snapshot();
      },
      onDisconnect: () => {
        subscribed = false;
        buffer = [];
        void snapshot();
      },
      onDelta: (delta) => {
        if (request || !current) {
          buffer.push(delta);
          if (buffer.length > 256) {
            buffer = [];
            void snapshot();
          }
          return;
        }
        const seq = BigInt(delta.bookSeq);
        if (seq <= current.seq) return;
        if (seq !== current.seq + 1n) {
          buffer = [delta];
          void snapshot();
          return;
        }
        current = applyDelta(current, delta);
        publish("Live");
      },
    });
    if (!subscribed) void snapshot();
    return () => {
      stopped = true;
      unsubscribe();
      request?.abort();
      clearTimeout(retry);
    };
  }, [conditionId]);

  return feed?.id === conditionId ? feed : undefined;
}

export function OrderBook({
  conditionId,
  onSelectPrice,
}: {
  conditionId: string;
  onSelectPrice?: (outcome: "YES" | "NO", tokenTick: number) => void;
}) {
  const feed = useBook(conditionId);
  const book = feed?.book;
  const [view, setView] = useState<"YES" | "NO">("YES");
  const [flashes, setFlashes] = useState<Map<string, number>>(new Map());
  const prevRef = useRef<BookState | null>(null);

  // detect size changes for the flash feedback — fast, subtle, then gone
  useEffect(() => {
    if (!book) return;
    const prev = prevRef.current;
    prevRef.current = book;
    if (!prev) return;
    const next = new Map<string, number>();
    for (const [side, levels] of [["BID", book.bids], ["ASK", book.asks]] as const) {
      const before = side === "BID" ? prev.bids : prev.asks;
      for (const [tick, shares] of levels) {
        if (before.get(tick) !== shares) next.set(`${side}:${tick}`, Date.now());
      }
    }
    if (next.size) {
      setFlashes((f) => new Map([...f, ...next]));
      const t = setTimeout(() => setFlashes(new Map()), 500);
      return () => clearTimeout(t);
    }
  }, [book]);

  const { bids, asks, maxSize } = useMemo(() => {
    const topLevels = (levels: Levels | undefined, bid: boolean): Level[] => {
      if (!levels) return [];
      let cumulative = 0n;
      return Array.from(levels, ([tick, shares]) => [view === "YES" ? tick : 100 - tick, shares] as const)
        .sort(([a], [b]) => bid ? b - a : a - b)
        .slice(0, VISIBLE_LEVELS)
        .map(([tick, shares]) => [tick, shares, cumulative += shares]);
    };
    const bids = topLevels(view === "YES" ? book?.bids : book?.asks, true);
    const asks = topLevels(view === "YES" ? book?.asks : book?.bids, false).reverse();
    const maxSize = [...bids, ...asks].reduce((max, [, shares]) => shares > max ? shares : max, 1n);
    return { bids, asks, maxSize };
  }, [book, view]);

  const status = feed?.status ?? "Syncing";
  const bestBid = bids[0]?.[0];
  const bestAsk = asks[asks.length - 1]?.[0];
  const spread = bestBid !== undefined && bestAsk !== undefined ? bestAsk - bestBid : undefined;
  const spreadLabel = !book
    ? (status === "Unavailable" ? "Retrying order book..." : "Loading order book...")
    : (bids.length || asks.length ? `spread ${spread !== undefined ? `${spread}¢` : "—"}` : "Book is empty");

  function renderSide(side: "ASK" | "BID", levels: Level[]) {
    return Array.from({ length: VISIBLE_LEVELS }, (_, slot) => {
      // Keep the best quote next to the spread, even on a one-sided or empty book.
      const level = levels[side === "ASK" ? slot - (VISIBLE_LEVELS - levels.length) : slot];
      if (!level) return <div key={`${side}-empty-${slot}`} aria-hidden className="h-8" />;
      const [tick, shares, cumulative] = level;
      const rawSide = view === "YES" ? side : side === "ASK" ? "BID" : "ASK";
      return (
        <LevelRow
          key={`${side}:${tick}`}
          side={side}
          tick={tick}
          shares={shares}
          cumulative={cumulative}
          maxSize={maxSize}
          flashing={flashes.has(`${rawSide}:${view === "YES" ? tick : 100 - tick}`)}
          onClick={onSelectPrice && (() => onSelectPrice(view, tick))}
        />
      );
    });
  }

  return (
    <section className="overflow-hidden rounded-xl border border-line bg-raised">
      <header className="flex h-14 items-center justify-between gap-2 border-b border-line px-4">
        <div className="flex min-w-0 items-center gap-2 whitespace-nowrap">
          <h2 className="text-[13px] font-medium text-ink-2">Order book</h2>
          <span role="status" className={`truncate text-xs ${status === "Live" ? "text-yes" : "text-ink-2"}`}>{status}</span>
        </div>
        <SegmentedControl
          className="w-32 shrink-0"
          label="Order book outcome"
          options={[
            { value: "YES", label: "Yes" },
            { value: "NO", label: "No" },
          ]}
          value={view}
          onChange={setView}
          tone={(v) => (v === "YES" ? "yes" : "no")}
        />
      </header>

      <div className="px-2">
        <div className={`${levelLayout} tnum text-[11px] text-ink-3`}>
          <span>Price</span>
          <span className="text-right">Shares</span>
          <span className="text-right">Depth</span>
        </div>
      </div>

      <div className="px-2 pb-2">
        {renderSide("ASK", asks)}
        <div className="flex h-8 items-center gap-3 px-2">
          <span className="tnum text-xs text-ink-3">{spreadLabel}</span>
          <div className="h-px flex-1 bg-line" />
        </div>
        {renderSide("BID", bids)}
      </div>
    </section>
  );
}

function LevelRow({
  side,
  tick,
  shares,
  cumulative,
  maxSize,
  flashing,
  onClick,
}: {
  side: "BID" | "ASK";
  tick: number;
  shares: bigint;
  cumulative: bigint;
  maxSize: bigint;
  flashing: boolean;
  onClick?: () => void;
}) {
  const bid = side === "BID";
  const widthPct = maxSize > 0n ? Number((shares * 1000n) / maxSize) / 10 : 0;
  return (
    <button
      type="button"
      onClick={onClick}
      disabled={!onClick}
      className={`${levelLayout} relative w-full rounded text-left transition-colors ${
        flashing ? (bid ? "animate-flash-yes" : "animate-flash-no") : ""
      }`}
    >
      <span
        aria-hidden
        className={`absolute inset-y-0.5 right-0 rounded-sm ${bid ? "bg-yes/8" : "bg-no/8"}`}
        style={{ width: `${widthPct}%` }}
      />
      <span className={`tnum relative text-[13px] font-medium ${bid ? "text-yes" : "text-no"}`}>
        {formatTick(tick)}
      </span>
      <span className="tnum relative truncate text-right text-[13px] text-ink">{formatShares(shares.toString())}</span>
      <span className="tnum relative truncate text-right text-[13px] text-ink-3">{formatShares(cumulative.toString())}</span>
    </button>
  );
}
