"use client";

import { useInfiniteQuery } from "@tanstack/react-query";
import { CircleDot } from "lucide-react";
import { useState } from "react";
import { getApiClient, isMockMode } from "@/lib/client";
import type { EventKind, EventStatus } from "@/lib/types";
import { EventCard } from "./event-card";
import { Button, SegmentedControl, Skeleton } from "./ui";

type KindFilter = "ALL" | EventKind;
type StageFilter = "ALL" | EventStatus;

const stages: { value: StageFilter; label: string }[] = [
  { value: "ALL", label: "All markets" },
  { value: "OPEN", label: "Trading" },
  { value: "CLOSED", label: "In resolution" },
  { value: "RESOLVED", label: "Resolved" },
];

export function MarketsView() {
  const [kind, setKind] = useState<KindFilter>("ALL");
  const [stage, setStage] = useState<StageFilter>("ALL");
  const api = getApiClient();
  const markets = useInfiniteQuery({
    queryKey: ["events", kind, stage],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) => api.listEvents({
      kind: kind === "ALL" ? undefined : kind,
      status: stage === "ALL" ? undefined : stage,
      cursor: pageParam,
    }),
    getNextPageParam: (page) => page.nextCursor,
  });
  const events = markets.data?.pages.flatMap((page) => page.events) ?? [];

  return (
    <div>
      <header className="market-heading relative isolate overflow-hidden rounded-xl border border-line px-5 py-6 sm:px-8 sm:py-8">
        <div className="mb-3 flex items-center gap-2 text-xs font-medium text-ink-2">
          <CircleDot size={13} className={isMockMode() ? "text-warn" : "text-accent-hover"} aria-hidden />
          {isMockMode() ? "Demo catalog" : "Market catalog"}
        </div>
        <h1 className="text-[clamp(2.25rem,5vw,3.5rem)] leading-[1.05] font-semibold tracking-[-0.045em] text-ink">Markets</h1>
        <p className="mt-3 max-w-md text-sm leading-relaxed text-ink-2">
          Compare prices while trading is open, follow the oracle after close, and see final outcomes.
        </p>
      </header>

      <div className="mt-5 mb-5 flex flex-wrap items-center justify-between gap-x-5 gap-y-3">
        <div role="group" aria-label="Market stage" className="flex flex-wrap items-center gap-1">
          {stages.map(({ value, label }) => (
            <button
              key={value}
              type="button"
              aria-pressed={stage === value}
              onClick={() => setStage(value)}
              className={`pressable min-h-10 rounded-md px-2.5 text-[13px] font-medium sm:px-3.5 ${
                stage === value ? "bg-overlay text-ink" : "hoverable text-ink-2 hover:text-ink"
              }`}
            >
              {label}
            </button>
          ))}
        </div>
        <SegmentedControl<KindFilter>
          className="w-full sm:w-60"
          label="Market type"
          options={[
            { value: "ALL", label: "All" },
            { value: "BINARY", label: "Binary" },
            { value: "NEGRISK", label: "NegRisk" },
          ]}
          value={kind}
          onChange={setKind}
        />
      </div>

      {markets.isLoading ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {Array.from({ length: 6 }, (_, i) => (
            <Skeleton key={i} className="h-44" />
          ))}
        </div>
      ) : markets.isError && !markets.data ? (
        <div role="alert" className="rounded-xl border border-line px-5 py-8">
          <h2 className="font-medium text-ink">Markets could not load</h2>
          <Button className="mt-3" size="sm" variant="outline" onClick={() => markets.refetch()}>Retry</Button>
        </div>
      ) : events.length > 0 ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {events.map((e) => <EventCard key={e.eventId} event={e} />)}
        </div>
      ) : (
        <div className="rounded-xl border border-dashed border-line-strong px-5 py-10">
          <h2 className="font-medium text-ink">No markets match these filters</h2>
          <p className="mt-1 text-sm text-ink-2">Try another stage or include all market types.</p>
        </div>
      )}
      {markets.hasNextPage && (
        <div className="mt-5">
          {markets.isFetchNextPageError && <p role="alert" className="mb-2 text-sm text-no">Could not load more markets.</p>}
          <Button variant="outline" disabled={markets.isFetchingNextPage} onClick={() => markets.fetchNextPage()}>
            {markets.isFetchingNextPage ? "Loading..." : "Load more markets"}
          </Button>
        </div>
      )}
    </div>
  );
}
