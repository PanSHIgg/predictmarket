import Link from "next/link";
import { Clock } from "lucide-react";
import type { MarketEvent } from "@/lib/types";
import { formatProb, relativeClose } from "@/lib/format";
import { Badge } from "./ui";

/**
 * Event card on the markets list. The probability bar is the information
 * hierarchy: exact numbers in mono, sentiment color only inside the bar.
 */
export function EventCard({ event, index }: { event: MarketEvent; index: number }) {
  const binary = event.kind === "BINARY";
  const primary = event.markets[0];
  return (
    <Link
      href={`/events/${event.eventId}`}
      className="pressable hoverable-line group block rounded-xl border border-line bg-raised p-4 transition-colors hover:bg-overlay"
      style={{ animation: `rise 260ms var(--ease-out-strong) ${Math.min(index, 8) * 45}ms both` }}
    >
      <div className="mb-2.5 flex items-center gap-2">
        <Badge tone={binary ? "accent" : "warn"}>{binary ? "Binary" : "NegRisk"}</Badge>
        <StatusBadge status={event.status} />
        <span className="ml-auto flex items-center gap-1 text-xs text-ink-3">
          <Clock size={12} />
          {relativeClose(event.closesAt)}
        </span>
      </div>

      <h3 className="mb-3.5 line-clamp-2 min-h-10 text-[15px] leading-snug font-medium text-ink group-hover:text-white">
        {event.title}
      </h3>

      {binary && primary ? (
        <BinaryProbability yesTick={primary.yesPriceTick} status={event.status} />
      ) : (
        <OutcomeRows event={event} />
      )}
    </Link>
  );
}

function StatusBadge({ status }: { status: MarketEvent["status"] }) {
  if (status === "OPEN") return <Badge tone="yes">Open</Badge>;
  if (status === "CLOSED") return <Badge>Closed</Badge>;
  return <Badge tone="neutral">Resolved</Badge>;
}

function BinaryProbability({ yesTick, status }: { yesTick?: number; status: MarketEvent["status"] }) {
  if (yesTick === undefined) {
    return <div className="text-xs text-ink-3">No quotes yet — be the first maker</div>;
  }
  const yes = yesTick;
  const no = 100 - yesTick;
  return (
    <div>
      <div className="mb-1.5 flex items-baseline justify-between">
        <span className="tnum text-lg font-semibold text-yes">{formatProb(yes)}</span>
        <span className="tnum text-sm text-no">{formatProb(no)}</span>
      </div>
      <div className="flex h-1.5 overflow-hidden rounded-full bg-no/25">
        <div
          className="rounded-full bg-yes transition-[width] duration-300 [transition-timing-function:var(--ease-out-strong)]"
          style={{ width: `${yes}%` }}
        />
      </div>
      <div className="mt-1.5 flex justify-between text-[11px] text-ink-3">
        <span>Yes {yes}¢</span>
        <span>No {no}¢</span>
      </div>
      {status !== "OPEN" && <div className="mt-1 text-[11px] text-ink-3">trading closed — awaiting resolution</div>}
    </div>
  );
}

function OutcomeRows({ event }: { event: MarketEvent }) {
  const sorted = [...event.markets].sort((a, b) => (b.yesPriceTick ?? 0) - (a.yesPriceTick ?? 0));
  const shown = sorted.slice(0, 3);
  const rest = sorted.length - shown.length;
  return (
    <div className="flex flex-col gap-2">
      {shown.map((m) => {
        const pct = m.yesPriceTick ?? 0;
        return (
          <div key={m.marketId} className="flex items-center gap-2.5">
            <span className="w-20 truncate text-xs text-ink-2">{m.outcomeLabel}</span>
            <div className="h-1 flex-1 overflow-hidden rounded-full bg-overlay">
              <div className="h-full rounded-full bg-yes/70" style={{ width: `${pct}%` }} />
            </div>
            <span className="tnum w-9 text-right text-xs text-ink">{formatProb(pct)}</span>
          </div>
        );
      })}
      {rest > 0 && <div className="text-[11px] text-ink-3">+{rest} more outcome{rest > 1 ? "s" : ""}</div>}
    </div>
  );
}
