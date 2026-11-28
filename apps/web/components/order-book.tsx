"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { getApiClient } from "@/lib/client";
import type { Book, BookDelta } from "@/lib/types";
import { formatShares, formatTick } from "@/lib/format";
import { SegmentedControl, Skeleton } from "./ui";

/**
 * YES-normalized order book with front-end NO mirroring (API_DESIGN.md §1:
 * the NO book is never read separately). Live updates follow the documented
 * recovery contract: buffer deltas, fetch the snapshot, drop anything not
 * newer, apply the rest in sequence, resync on gaps.
 */

type Levels = Map<number, bigint>;

interface BookState {
  seq: bigint;
  bids: Levels;
  asks: Levels;
}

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
  const api = getApiClient();
  const [state, setState] = useState<BookState | null>(null);
  const bufferRef = useRef<BookDelta[]>([]);
  const readyRef = useRef(false);

  const snapshot = useQuery({
    queryKey: ["book", conditionId],
    queryFn: () => api.getBook(conditionId!),
    enabled: !!conditionId,
  });

  useEffect(() => {
    if (!conditionId) return;
    setState(null);
    bufferRef.current = [];
    readyRef.current = false;

    const ingest = (delta: BookDelta) => {
      if (!readyRef.current) {
        bufferRef.current.push(delta);
        return;
      }
      setState((prev) => {
        if (!prev) return prev;
        const seq = BigInt(delta.bookSeq);
        if (seq <= prev.seq) return prev;
        return applyDelta(prev, delta);
      });
    };

    const unsub = api.subscribeBook(conditionId, ingest, () => {
      readyRef.current = false;
      snapshot.refetch();
    });

    return unsub;
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [conditionId]);

  useEffect(() => {
    if (!snapshot.data) return;
    let base = fromSnapshot(snapshot.data);
    for (const d of bufferRef.current) {
      if (BigInt(d.bookSeq) > base.seq) base = applyDelta(base, d);
    }
    bufferRef.current = [];
    readyRef.current = true;
    setState(base);
  }, [snapshot.data]);

  return state;
}

export function OrderBook({
  conditionId,
  onSelectPrice,
}: {
  conditionId: string;
  onSelectPrice?: (outcome: "YES" | "NO", tokenTick: number) => void;
}) {
  const book = useBook(conditionId);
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

  type Row = [tick: number, shares: bigint, cumulative: bigint];
  const rows = useMemo(() => {
    const emptyResult = { asks: [] as Row[], bids: [] as Row[], maxSize: 1n };
    if (!book) return emptyResult;
    const yesBids = [...book.bids.entries()].sort((a, b) => b[0] - a[0]);
    const yesAsks = [...book.asks.entries()].sort((a, b) => b[0] - a[0]); // best (lowest) last
    // mirror into NO coordinates when asked: NO bid @ n = YES ask @ 100−n, and vice versa
    const bidLevels = view === "YES" ? yesBids : yesAsks.map(([t, s]) => [100 - t, s] as [number, bigint]).sort((a, b) => b[0] - a[0]);
    const askLevels = view === "YES" ? yesAsks : yesBids.map(([t, s]) => [100 - t, s] as [number, bigint]).sort((a, b) => b[0] - a[0]);
    const all = [...bidLevels, ...askLevels];
    const maxSize = all.reduce((m, [, s]) => (s > m ? s : m), 1n);
    // cumulative depth runs outward from the spread on both sides
    const withCum = (levels: [number, bigint][], bestFirst: boolean): Row[] => {
      const ordered = bestFirst ? levels : [...levels].reverse();
      let cum = 0n;
      const out = ordered.map(([t, s]): Row => {
        cum += s;
        return [t, s, cum];
      });
      return bestFirst ? out : out.reverse();
    };
    return { asks: withCum(askLevels, false), bids: withCum(bidLevels, true), maxSize };
  }, [book, view]);

  if (!book) {
    return (
      <div className="rounded-xl border border-line bg-raised p-4">
        <Skeleton className="mb-3 h-8 w-40" />
        <Skeleton className="h-72" />
      </div>
    );
  }

  const bestBid = rows.bids[0]?.[0];
  const bestAsk = rows.asks[rows.asks.length - 1]?.[0];
  const spread = bestBid !== undefined && bestAsk !== undefined ? bestAsk - bestBid : undefined;

  return (
    <section className="overflow-hidden rounded-xl border border-line bg-raised">
      <header className="flex items-center justify-between border-b border-line px-4 py-2.5">
        <h2 className="text-[13px] font-medium text-ink-2">Order book</h2>
        <SegmentedControl
          className="w-32"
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

      <div className="tnum grid grid-cols-[64px_1fr_1fr] gap-x-3 px-4 pt-2 pb-1 text-[11px] text-ink-3">
        <span>Price</span>
        <span className="text-right">Shares</span>
        <span className="text-right">Depth</span>
      </div>

      <div className="flex max-h-104 flex-col overflow-y-auto px-2 pb-2">
        {rows.asks.map(([tick, shares, cum]) => (
          <LevelRow
            key={`a${tick}`}
            side="ASK"
            tick={tick}
            shares={shares}
            cumulative={cum}
            maxSize={rows.maxSize}
            flashing={flashes.has(`${view === "YES" ? "ASK" : "BID"}:${view === "YES" ? tick : 100 - tick}`)}
            onClick={onSelectPrice && (() => onSelectPrice(view, tick))}
          />
        ))}

        <div className="my-1 flex items-center gap-3 px-2 py-1.5">
          <span className="tnum text-xs text-ink-3">
            spread {spread !== undefined ? `${spread}¢` : "—"}
          </span>
          <div className="h-px flex-1 bg-line" />
        </div>

        {rows.bids.map(([tick, shares, cum]) => (
          <LevelRow
            key={`b${tick}`}
            side="BID"
            tick={tick}
            shares={shares}
            cumulative={cum}
            maxSize={rows.maxSize}
            flashing={flashes.has(`${view === "YES" ? "BID" : "ASK"}:${view === "YES" ? tick : 100 - tick}`)}
            onClick={onSelectPrice && (() => onSelectPrice(view, tick))}
          />
        ))}
        {rows.bids.length === 0 && rows.asks.length === 0 && (
          <div className="px-2 py-10 text-center text-xs text-ink-3">
            Book is empty — the first maker sets the market
          </div>
        )}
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
      className={`group relative grid grid-cols-[64px_1fr_1fr] items-center gap-x-3 rounded px-2 py-[5px] text-left transition-colors ${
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
      <span className="tnum relative text-right text-[13px] text-ink">{formatShares(shares.toString())}</span>
      <span className="tnum relative text-right text-[13px] text-ink-3">{formatShares(cumulative.toString())}</span>
    </button>
  );
}
