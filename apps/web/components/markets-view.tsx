"use client";

import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { getApiClient } from "@/lib/client";
import type { EventKind } from "@/lib/types";
import { EventCard } from "./event-card";
import { SegmentedControl, Skeleton } from "./ui";

type KindFilter = "ALL" | EventKind;

export function MarketsView() {
  const [kind, setKind] = useState<KindFilter>("ALL");
  const api = getApiClient();
  const { data, isLoading } = useQuery({
    queryKey: ["events", kind],
    queryFn: () => api.listEvents(kind === "ALL" ? {} : { kind }),
  });

  return (
    <div>
      <div className="mb-5 flex items-center justify-between gap-4">
        <h1 className="text-xl font-semibold tracking-tight text-ink">Markets</h1>
        <SegmentedControl<KindFilter>
          className="w-64"
          options={[
            { value: "ALL", label: "All" },
            { value: "BINARY", label: "Binary" },
            { value: "NEGRISK", label: "NegRisk" },
          ]}
          value={kind}
          onChange={setKind}
        />
      </div>

      {isLoading ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {Array.from({ length: 6 }, (_, i) => (
            <Skeleton key={i} className="h-44" />
          ))}
        </div>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {data?.events.map((e, i) => <EventCard key={e.eventId} event={e} index={i} />)}
        </div>
      )}
    </div>
  );
}
