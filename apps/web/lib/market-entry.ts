import type { Market, Resolution } from "./types";

export type MarketView = "trade" | "positions" | "resolution";

export function eventHref(eventId: string, view: MarketView, marketId: string) {
  return `/events/${encodeURIComponent(eventId)}?${new URLSearchParams({ view, market: marketId })}`;
}

export function marketResolution(market: Market): Resolution {
  return market.resolution ?? {
    phase: market.status === "OPEN" ? "TRADING" : market.status === "RESOLVED" ? "RESOLVED" : "AWAITING_PROPOSAL",
  };
}

export const resolutionLabel: Record<Resolution["phase"], string> = {
  TRADING: "Trading open",
  AWAITING_PROPOSAL: "Awaiting proposal",
  PROPOSED: "Outcome proposed",
  DISPUTED: "Dispute in progress",
  AWAITING_FINALIZATION: "Awaiting finalization",
  RESOLVED: "Payouts published",
};
