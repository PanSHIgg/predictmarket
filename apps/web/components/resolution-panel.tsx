"use client";

import { useEffect, useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ArrowUpRight } from "lucide-react";
import Link from "next/link";
import { toast } from "sonner";
import { isMockMode } from "@/lib/client";
import { formatTime } from "@/lib/format";
import { eventHref, marketResolution, resolutionLabel } from "@/lib/market-entry";
import { getPositionOps } from "@/lib/position-ops";
import type { Market, MarketEvent } from "@/lib/types";
import { useWallet } from "@/lib/wallet";
import { Badge, Button, Spinner } from "./ui";

type ResolutionAction = { kind: "propose"; outcome: "YES" | "NO" } | { kind: "dispute" | "resolve" };

export function ResolutionPanel({ market, event }: { market: Market; event: MarketEvent }) {
  const resolution = marketResolution(market);
  const { status } = useWallet();
  const signedIn = status === "signed-in";
  const queryClient = useQueryClient();
  const demo = isMockMode();
  const [now, setNow] = useState(() => Date.now());
  const phase = resolution.phase;
  const livenessEnd = resolution.livenessEndsAt ? Date.parse(resolution.livenessEndsAt) : 0;
  const livenessOpen = phase === "PROPOSED" && livenessEnd > now;
  useEffect(() => {
    if (!livenessOpen) return;
    const timer = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(timer);
  }, [livenessOpen]);

  const act = useMutation({
    mutationFn: async (action: ResolutionAction) => {
      const ops = getPositionOps();
      if (action.kind === "propose") await ops.proposeResolution(market, action.outcome);
      if (action.kind === "dispute") await ops.disputeResolution(market);
      if (action.kind === "resolve") await ops.resolveMarket(market);
    },
    onSuccess: (_, action) => {
      const msgs = {
        propose: "Demo proposal submitted",
        dispute: "Demo proposal disputed. A new proposal can be submitted.",
        resolve: "Demo payout published",
      } as const;
      toast.success(msgs[action.kind]);
      return Promise.all([
        queryClient.invalidateQueries({ queryKey: ["event", market.eventId] }),
        queryClient.invalidateQueries({ queryKey: ["events"] }),
        queryClient.invalidateQueries({ queryKey: ["positions"] }),
      ]);
    },
    onError: (e) => toast.error("Resolution action failed", { description: e instanceof Error ? e.message : "unknown error" }),
  });

  const step = phase === "TRADING" ? 0 : phase === "RESOLVED" ? 2 : 1;
  const canAct = demo && signedIn;

  return (
    <section className="min-w-0 rounded-xl border border-line bg-raised">
      <div className="p-5">
        <div className="mb-2 flex flex-wrap items-center gap-2">
          <p className="text-xs font-medium text-ink-2">UMA Optimistic Oracle</p>
          <Badge tone={demo ? "warn" : "neutral"}>{demo ? "Demo" : "Read only"}</Badge>
        </div>
        <h2 className="text-2xl font-semibold tracking-tight text-ink">{resolutionLabel[phase]}</h2>
      </div>
      <ol aria-label="Resolution progress" className="grid grid-cols-3 divide-x divide-line border-y border-line bg-base/50">
        {["Trading", "Oracle review", "Payout"].map((label, index) => (
          <li key={label} aria-current={index === step ? "step" : undefined} className={`flex flex-wrap items-baseline gap-x-2 gap-y-0.5 p-3 text-xs sm:px-5 ${index === step ? "bg-accent-soft text-ink" : "text-ink-2"}`}>
            <span className="tnum text-[10px]">{`0${index + 1}`}</span> {label}
          </li>
        ))}
      </ol>

      <div className="space-y-3 p-5 text-sm leading-relaxed text-ink-2">
        {phase === "TRADING" && <p>Proposals open after trading closes. A challenge window then gives participants time to dispute the proposed outcome.</p>}

        {phase === "AWAITING_PROPOSAL" && (
          <>
            <p>Trading has closed. A participant can post a bond to propose the outcome.</p>
            {canAct && (
              <div className="flex flex-wrap gap-2">
                <Button variant="yes" disabled={act.isPending} onClick={() => act.mutate({ kind: "propose", outcome: "YES" })}>Propose Yes</Button>
                <Button variant="no" disabled={act.isPending} onClick={() => act.mutate({ kind: "propose", outcome: "NO" })}>Propose No</Button>
              </div>
            )}
          </>
        )}

        {phase === "PROPOSED" && (
          <>
            {resolution.proposedOutcome && <p>Proposed outcome: <strong className="text-ink">{resolution.proposedOutcome}</strong></p>}
            <p>{livenessOpen ? (demo ? `Challenge window: ${Math.ceil((livenessEnd - now) / 1000)}s remaining.` : `Challenge window ends ${formatTime(resolution.livenessEndsAt!)}.`) : livenessEnd > 0 ? "The challenge window has ended." : "Waiting for the challenge window timestamp."}</p>
            {canAct && livenessEnd > 0 && (
              <Button variant={livenessOpen ? "outline" : "primary"} disabled={act.isPending} onClick={() => act.mutate({ kind: livenessOpen ? "dispute" : "resolve" })}>
                {act.isPending && <Spinner />} {livenessOpen ? "Dispute outcome" : "Publish payout"}
              </Button>
            )}
          </>
        )}

        {phase === "DISPUTED" && <p>The proposal was challenged. This market is waiting for the oracle to determine the outcome or reopen the request.</p>}
        {phase === "AWAITING_FINALIZATION" && <p>This option has been reported. The event must finalize as a whole before shares can be redeemed.</p>}
        {event.kind === "NEGRISK" && event.reportedOutcomes !== undefined && (
          <p className="tnum text-xs">{event.reportedOutcomes} outcome reports recorded</p>
        )}

        {phase === "RESOLVED" && (
          <>
            {resolution.winningOutcome && <p>Winning side: <strong className="text-ink">{resolution.winningOutcome}</strong></p>}
            {resolution.yesPayout !== undefined && resolution.noPayout !== undefined && (
              <p className="tnum text-xs">Payout weights: YES {resolution.yesPayout} / NO {resolution.noPayout}</p>
            )}
            <Link href={eventHref(event.eventId, "positions", market.marketId)} scroll={false} className="inline-flex items-center gap-1.5 font-medium text-accent-hover hover:text-ink">
              View positions and payouts <ArrowUpRight size={14} aria-hidden />
            </Link>
          </>
        )}

        {step === 1 && (demo
          ? <p className="border-t border-line pt-3 text-xs">{signedIn ? "Demo only. A dispute reopens the proposal here; no DVM vote or bond transfer is simulated." : "Sign in from the header to try proposal actions in demo mode."}</p>
          : <p className="border-t border-line pt-3 text-xs">This view tracks the API's confirmed state. Oracle transactions are not connected in the app.</p>)}
      </div>
    </section>
  );
}
