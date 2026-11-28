"use client";

import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { ArrowLeft, ArrowUpRight, CandlestickChart, Clock, Layers3, Scale } from "lucide-react";
import { getApiClient, isMockMode } from "@/lib/client";
import { formatProb, formatTick, relativeClose } from "@/lib/format";
import { eventHref, marketResolution, resolutionLabel, type MarketView } from "@/lib/market-entry";
import type { Market } from "@/lib/types";
import { MarketOrders } from "./market-orders";
import { MarketPositions } from "./market-positions";
import { OrderBook } from "./order-book";
import { ResolutionPanel } from "./resolution-panel";
import { TradePanel } from "./trade-panel";
import { Badge, Button, Skeleton } from "./ui";

const views = [
  { id: "trade", label: "Trade", icon: CandlestickChart },
  { id: "positions", label: "Positions", icon: Layers3 },
  { id: "resolution", label: "Resolution", icon: Scale },
] as const;

export function EventTerminal({ eventId, marketId, view }: { eventId: string; marketId?: string; view?: MarketView }) {
  const api = getApiClient();
  const { data: event, isLoading, refetch } = useQuery({
    queryKey: ["event", eventId],
    queryFn: () => api.getEvent(eventId),
    refetchInterval: isMockMode() ? false : 15_000,
  });

  if (isLoading) {
    return (
      <div className="space-y-4">
        <Skeleton className="h-7 w-2/3" />
        <Skeleton className="h-4 w-1/3" />
        <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_22rem]">
          <Skeleton className="h-96" />
          <Skeleton className="h-96" />
        </div>
      </div>
    );
  }

  const market = marketId ? event?.markets.find((m) => m.marketId === marketId) : event?.markets[0];
  if (!event || !market) {
    return (
      <div className="rounded-xl border border-line bg-raised px-5 py-8">
        <h1 className="text-lg font-semibold text-ink">
          {!event ? "Event could not load" : marketId ? "This outcome is not available" : "No registered markets for this event"}
        </h1>
        <div className="mt-3 flex items-center gap-4">
          <Link href="/" className="text-sm font-medium text-accent-hover hover:text-ink">Back to markets</Link>
          {!event && <Button size="sm" variant="outline" onClick={() => refetch()}>Retry</Button>}
        </div>
      </div>
    );
  }

  const phase = marketResolution(market).phase;
  const activeView = view ?? (phase === "TRADING" ? "trade" : "resolution");
  const href = (next: MarketView) => eventHref(event.eventId, next, market.marketId);

  return (
    <div>
      <header className="mb-5">
        <Link href="/" className="mb-4 inline-flex items-center gap-1.5 text-[13px] text-ink-2 hover:text-ink">
          <ArrowLeft size={14} aria-hidden /> Markets
        </Link>
        <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
          <Badge tone={event.kind === "BINARY" ? "accent" : "warn"}>
            {event.kind === "BINARY" ? "Binary" : "NegRisk"}
          </Badge>
          <span className="flex items-center gap-1.5 text-xs text-ink-2">
            <Clock size={13} aria-hidden /> {relativeClose(event.closesAt)}
          </span>
        </div>
        <h1 className="mt-3 max-w-4xl text-[clamp(1.85rem,3.8vw,3.25rem)] leading-[1.1] font-semibold tracking-[-0.045em] text-balance text-ink">
          {event.title}
        </h1>
      </header>

      {event.kind === "NEGRISK" && (
        <nav aria-label="Choose outcome" className="mb-5">
          <p className="mb-2 text-xs font-medium text-ink-2">Select an outcome</p>
          <div className="flex flex-wrap gap-2">
            {event.markets.map((m) => {
              const active = market.marketId === m.marketId;
              return (
                <Link
                  key={m.marketId}
                  href={eventHref(event.eventId, activeView, m.marketId)}
                  scroll={false}
                  aria-current={active ? "true" : undefined}
                  className={`pressable flex min-h-10 min-w-0 items-center gap-2 rounded-md border px-3 text-[13px] ${
                    active ? "border-accent/60 bg-accent-soft text-ink" : "border-line bg-raised text-ink-2 hover:text-ink"
                  }`}
                >
                  <span className="wrap-anywhere">{m.outcomeLabel}</span>
                  {m.status === "OPEN" && m.yesPriceTick !== undefined && (
                    <span className="tnum text-xs text-ink-2">{formatProb(m.yesPriceTick)}</span>
                  )}
                </Link>
              );
            })}
          </div>
        </nav>
      )}

      <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 border-t border-line py-3">
        <Link href={href("resolution")} scroll={false} className="group inline-flex min-h-8 items-center gap-2 text-[13px] font-medium text-ink-2 hover:text-ink">
          <span className={`size-1.5 rounded-full ${phase === "TRADING" ? "bg-yes" : phase === "RESOLVED" ? "bg-accent" : "bg-warn"}`} aria-hidden />
          {resolutionLabel[phase]}
          <ArrowUpRight size={13} className="text-ink-3 group-hover:text-ink" aria-hidden />
        </Link>
        {phase === "TRADING" && market.yesPriceTick !== undefined ? (
          <div className="tnum flex gap-4 text-xs">
            <span className="text-yes">Yes {formatTick(market.yesPriceTick)}</span>
            <span className="text-no">No {formatTick(100 - market.yesPriceTick)}</span>
          </div>
        ) : phase === "RESOLVED" && (
          <Link href={href("positions")} scroll={false} className="text-xs font-medium text-accent-hover hover:text-ink">
            Check payout eligibility
          </Link>
        )}
      </div>

      <nav aria-label="Market workspace" className="mb-5 grid grid-cols-3 border-b border-line sm:flex sm:gap-2">
        {views.map(({ id, label, icon: Icon }) => (
          <Link
            key={id}
            href={href(id)}
            scroll={false}
            aria-current={activeView === id ? "page" : undefined}
            className={`flex min-h-12 items-center justify-center gap-1.5 border-b-2 px-2 text-[13px] font-medium transition-colors sm:gap-2 sm:px-5 ${
              activeView === id ? "border-accent text-ink" : "border-transparent text-ink-2 hover:text-ink"
            }`}
          >
            <Icon size={15} aria-hidden /> {label}
          </Link>
        ))}
      </nav>

      {activeView === "trade" && <TradingWorkspace key={market.marketId} market={market} />}
      {activeView === "positions" && <MarketPositions key={market.marketId} market={market} event={event} />}
      {activeView === "resolution" && (
        <div className="grid items-start gap-5 lg:grid-cols-[minmax(0,1.2fr)_minmax(0,1fr)]">
          <ResolutionPanel key={market.marketId} market={market} event={event} />
          <div className="min-w-0 space-y-5">
            <section className="rounded-xl border border-line bg-raised p-5">
              <h2 className="mb-2 font-medium text-ink">Resolution rules</h2>
              <p className="text-[13px] leading-relaxed wrap-anywhere text-ink-2">{event.rules}</p>
              <p className="mt-3 text-xs leading-relaxed wrap-anywhere text-ink-2">
                Source: {event.resolutionSource || "UMA Optimistic Oracle V2"}
              </p>
            </section>
            <details className="rounded-xl border border-line bg-raised px-5 py-4">
              <summary className="cursor-pointer text-[13px] font-medium text-ink-2">Market identifiers</summary>
              <dl className="mt-4 grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-2 text-xs">
                <MetaRow label="Condition" value={market.conditionId} mono />
                <MetaRow label="YES token" value={market.yesTokenId} mono />
                <MetaRow label="NO token" value={market.noTokenId} mono />
                <MetaRow label="Closes at" value={new Date(market.closesAt).toUTCString().replace("GMT", "UTC")} />
                <MetaRow label="Tick / step" value={`${market.tickSize} / ${market.sizeStep}`} mono />
                <MetaRow label="Fee receiver" value={market.feeReceiver} mono />
                <MetaRow label="Verifier" value={market.signingDomain.verifyingContract} mono />
                <MetaRow label="Chain" value={`${market.signingDomain.chainId} / domain v${market.signingDomain.version}`} mono />
              </dl>
            </details>
          </div>
        </div>
      )}
    </div>
  );
}

function TradingWorkspace({ market }: { market: Market }) {
  const [tokenOutcome, setTokenOutcome] = useState<"YES" | "NO">("YES");
  const [priceTick, setPriceTick] = useState(market.yesPriceTick ?? 50);
  const trading = market.status === "OPEN" && marketResolution(market).phase === "TRADING";
  const onPriceChange = (tick: number) => {
    setPriceTick(Math.min(99, Math.max(1, Math.round(tick))));
  };

  return (
    <div className="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_minmax(20rem,22rem)]">
      <div className="min-w-0 lg:sticky lg:top-20 lg:col-start-2 lg:row-start-1">
        {trading ? (
          <TradePanel
            market={market}
            outcome={tokenOutcome}
            onOutcomeChange={(next) => {
              if (next !== tokenOutcome) setPriceTick((tick) => 100 - tick);
              setTokenOutcome(next);
            }}
            priceTick={priceTick}
            onPriceChange={onPriceChange}
          />
        ) : (
          <section className="rounded-xl border border-line bg-raised p-5">
            <h2 className="font-medium text-ink">Trading is closed</h2>
            <p className="mt-1 text-sm text-ink-2">New orders are no longer accepted.</p>
            <Link href={eventHref(market.eventId, "resolution", market.marketId)} scroll={false} className="mt-3 inline-flex text-sm font-medium text-accent-hover hover:text-ink">
              Go to resolution
            </Link>
          </section>
        )}
      </div>
      <div className="min-w-0 space-y-5 lg:col-start-1 lg:row-start-1">
        <OrderBook conditionId={market.conditionId} onSelectPrice={trading ? (outcome, tick) => {
          setTokenOutcome(outcome);
          onPriceChange(tick);
        } : undefined} />
        <MarketOrders marketId={market.marketId} />
      </div>
    </div>
  );
}

function MetaRow({ label, value, mono }: { label: string; value: string; mono?: boolean }) {
  return (
    <>
      <dt className="text-ink-3">{label}</dt>
      <dd className={`${mono ? "tnum" : ""} wrap-anywhere text-ink-2`}>
        {value}
      </dd>
    </>
  );
}
