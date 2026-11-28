"use client";

import { useEffect, useRef, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { ArrowLeft, Clock, Scale } from "lucide-react";
import { getApiClient } from "@/lib/client";
import { formatProb, relativeClose } from "@/lib/format";
import type { Market } from "@/lib/types";
import { OrderBook } from "./order-book";
import { TradePanel } from "./trade-panel";
import { MarketOrders } from "./market-orders";
import { ResolutionPanel } from "./resolution-panel";
import { SplitPanel } from "./split-panel";
import { Badge, Skeleton } from "./ui";

/**
 * Event terminal: market context, the book, and trade composition share one
 * screen. For NegRisk events the outcome picker switches the sub-market —
 * each option is its own YES/NO book under the hood.
 */
export function EventTerminal({ eventId }: { eventId: string }) {
  const api = getApiClient();
  const { data: event, isLoading } = useQuery({
    queryKey: ["event", eventId],
    queryFn: () => api.getEvent(eventId),
  });

  const [outcomeIndex, setOutcomeIndex] = useState(0);
  const [tokenOutcome, setTokenOutcome] = useState<"YES" | "NO">("YES");
  const [priceTick, setPriceTick] = useState(50);

  const market: Market | undefined = event?.markets[Math.min(outcomeIndex, (event?.markets.length ?? 1) - 1)];

  // seed the ticket with the mid the first time a market quotes in
  const seededRef = useRef(new Set<string>());
  useEffect(() => {
    if (market && market.yesPriceTick !== undefined && !seededRef.current.has(market.marketId)) {
      seededRef.current.add(market.marketId);
      setPriceTick(market.yesPriceTick);
    }
  }, [market]);

  if (isLoading || !event) {
    return (
      <div className="space-y-4">
        <Skeleton className="h-7 w-2/3" />
        <Skeleton className="h-4 w-1/3" />
        <div className="grid gap-5 xl:grid-cols-[1fr_340px]">
          <Skeleton className="h-96" />
          <Skeleton className="h-96" />
        </div>
      </div>
    );
  }

  if (!market) return null;
  const yesTick = market.yesPriceTick;

  return (
    <div>
      <div className="mb-4">
        <Link
          href="/"
          className="pressable mb-3 inline-flex items-center gap-1 text-[13px] text-ink-3 hover:text-ink-2"
        >
          <ArrowLeft size={13} />
          Markets
        </Link>
        <div className="flex flex-wrap items-center gap-2">
          <Badge tone={event.kind === "BINARY" ? "accent" : "warn"}>{event.kind === "BINARY" ? "Binary" : "NegRisk"}</Badge>
          <Badge tone={event.status === "OPEN" ? "yes" : "neutral"}>{event.status.toLowerCase()}</Badge>
          <span className="flex items-center gap-1 text-xs text-ink-3">
            <Clock size={12} />
            {relativeClose(event.closesAt)}
          </span>
          <span className="flex items-center gap-1 text-xs text-ink-3">
            <Scale size={12} />
            {event.resolutionSource}
          </span>
        </div>
        <h1 className="mt-2 max-w-3xl text-2xl font-semibold tracking-tight text-ink">{event.title}</h1>
      </div>

      {/* resolution state is a market-wide signal — whether the price is still
          live or the outcome is proposed/locked matters to every viewer, so it
          sits as a top banner rather than buried in a column (returns null
          while trading) */}
      <div className="mb-5"><ResolutionPanel key={market.marketId} market={market} /></div>

      {event.kind === "NEGRISK" && (
        <div className="mb-5 flex flex-wrap gap-2">
          {event.markets.map((m, i) => {
            const active = i === outcomeIndex;
            return (
              <button
                key={m.marketId}
                onClick={() => setOutcomeIndex(i)}
                className={`pressable flex items-center gap-2 rounded-full border px-3.5 py-1.5 text-[13px] transition-colors ${
                  active ? "border-accent/60 bg-accent-soft text-ink" : "border-line bg-raised text-ink-2 hover:text-ink"
                }`}
              >
                <span>{m.outcomeLabel}</span>
                {m.yesPriceTick !== undefined && (
                  <span className={`tnum text-xs ${active ? "text-accent-hover" : "text-ink-3"}`}>
                    {formatProb(m.yesPriceTick)}
                  </span>
                )}
              </button>
            );
          })}
        </div>
      )}

      <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_320px_340px]">
        <div className="order-1 min-w-0 space-y-5">
          <section className="rounded-xl border border-line bg-raised px-5 py-4">
            <div className="flex flex-wrap items-end gap-x-8 gap-y-3">
              <div>
                <div className="mb-0.5 text-[11px] font-medium tracking-wide text-ink-3 uppercase">
                  {market.outcomeLabel} — implied probability
                </div>
                <div className="tnum flex items-baseline gap-2">
                  <span className="text-4xl font-semibold tracking-tight text-yes">
                    {yesTick !== undefined ? formatProb(yesTick) : "—"}
                  </span>
                  {yesTick !== undefined && <span className="text-sm text-ink-3">yes {yesTick}¢</span>}
                </div>
              </div>
              <Stat label="Fee rate" value={`${(market.feeRateBps / 100).toFixed(0)}%`} />
              {event.kind === "NEGRISK" && event.reportedOutcomes !== undefined && (
                <Stat label="Reports in" value={`${event.reportedOutcomes}/${event.markets.length}`} />
              )}
            </div>
          </section>

          <MarketOrders marketId={market.marketId} />

          <section className="rounded-xl border border-line bg-raised p-5">
            <h2 className="mb-2 text-[13px] font-medium text-ink-2">Resolution rules</h2>
            <p className="text-[13px] leading-relaxed text-ink-2">{event.rules}</p>
            <p className="mt-3 text-xs leading-relaxed text-ink-3">
              Outcomes are reported through the UMA Optimistic Oracle with a dispute window; NegRisk events finalize
              atomically once every option has a report and exactly one resolves YES. Trading uses off-chain matching
              with non-custodial on-chain settlement — the backend never holds user funds.
            </p>
          </section>

          <section className="rounded-xl border border-line bg-raised px-5 py-4">
            <h2 className="mb-3 text-[13px] font-medium text-ink-2">Market info</h2>
            <dl className="grid grid-cols-[auto_1fr] gap-x-6 gap-y-2 text-xs">
              <MetaRow label="Condition" value={market.conditionId} mono truncate />
              <MetaRow label="YES token" value={market.yesTokenId} mono />
              <MetaRow label="NO token" value={market.noTokenId} mono />
              <MetaRow label="Closes at" value={new Date(market.closesAt).toUTCString().replace("GMT", "UTC")} />
              <MetaRow label="Tick / step" value={`${market.tickSize} / ${market.sizeStep}`} mono />
              <MetaRow label="Fee receiver" value={market.feeReceiver} mono truncate />
              <MetaRow label="Verifier" value={market.signingDomain.verifyingContract} mono truncate />
              <MetaRow label="Chain" value={`${market.signingDomain.chainId} · domain v${market.signingDomain.version}`} mono />
            </dl>
          </section>
        </div>

        <div className="order-3 xl:order-2">
          <OrderBook
            conditionId={market.conditionId}
            onSelectPrice={(outcome, tick) => {
              setTokenOutcome(outcome);
              onPriceChangeSafe(tick);
            }}
          />
        </div>

        <div className="order-2 xl:order-3 xl:sticky xl:top-20">
          <TradePanel
            market={market}
            outcome={tokenOutcome}
            onOutcomeChange={(next) => {
              // the same odds expressed in the other token: YES 42¢ mirrors to NO 58¢
              if (next !== tokenOutcome) setPriceTick(100 - priceTick);
              setTokenOutcome(next);
            }}
            priceTick={priceTick}
            onPriceChange={onPriceChangeSafe}
          />
          <div className="mt-4">
            <SplitPanel market={market} />
          </div>
        </div>
      </div>
    </div>
  );

  function onPriceChangeSafe(tick: number) {
    setPriceTick(Math.min(99, Math.max(1, Math.round(tick))));
  }
}

function Stat({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <div className="mb-0.5 text-[11px] font-medium tracking-wide text-ink-3 uppercase">{label}</div>
      <div className="tnum text-sm text-ink">{value}</div>
    </div>
  );
}

function MetaRow({ label, value, mono, truncate }: { label: string; value: string; mono?: boolean; truncate?: boolean }) {
  return (
    <>
      <dt className="text-ink-3">{label}</dt>
      <dd className={`${mono ? "tnum" : ""} text-ink-2 ${truncate ? "truncate" : ""}`} title={value}>
        {value}
      </dd>
    </>
  );
}
