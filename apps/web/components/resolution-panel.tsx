"use client";

import { useEffect, useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { ShieldCheck } from "lucide-react";
import { formatTime } from "@/lib/format";
import { getPositionOps } from "@/lib/position-ops";
import type { Market, Resolution } from "@/lib/types";
import { useWallet } from "@/lib/wallet";
import { Badge, Button, Spinner } from "./ui";

/**
 * UMA resolution lifecycle for one market. The panel is phase-driven: quiet
 * while trading, actionable once the market closes — propose is permissionless
 * with a bond, undisputed proposals resolve after liveness, disputes escalate
 * to the DVM. Resolution state lives behind position-ops; mock and chain
 * implementations are interchangeable.
 */
export function ResolutionPanel({ market }: { market: Market }) {
  const resolution: Resolution = market.resolution ?? { phase: market.status === "OPEN" ? "TRADING" : "AWAITING_PROPOSAL" };
  const { status } = useWallet();
  const signedIn = status === "signed-in";
  const queryClient = useQueryClient();
  const ops = getPositionOps();
  const [now, setNow] = useState(() => Date.now());

  const livenessEnd = resolution.livenessEndsAt ? Date.parse(resolution.livenessEndsAt) : 0;
  const livenessOpen = resolution.phase === "PROPOSED" && livenessEnd > now;
  useEffect(() => {
    if (!livenessOpen) return;
    const timer = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(timer);
  }, [livenessOpen]);

  const invalidate = () => {
    queryClient.invalidateQueries({ queryKey: ["event"] });
    queryClient.invalidateQueries({ queryKey: ["positions"] });
  };
  const act = useMutation({
    mutationFn: async (action: { kind: "propose" | "dispute" | "resolve"; outcome?: "YES" | "NO" }) => {
      if (action.kind === "propose") await ops.proposeResolution(market, action.outcome!);
      if (action.kind === "dispute") await ops.disputeResolution(market);
      if (action.kind === "resolve") await ops.resolveMarket(market);
    },
    onSuccess: (_, action) => {
      const msgs = {
        propose: `Outcome proposed — liveness window open for disputes`,
        dispute: "Disputed — escalated; the request reopens for a new proposal",
        resolve: "Market resolved — payouts written, winners can redeem",
      } as const;
      toast.success(msgs[action.kind]);
      invalidate();
    },
    onError: (e) => toast.error("Resolution action failed", { description: e instanceof Error ? e.message : "unknown error" }),
  });

  if (resolution.phase === "TRADING") return null;

  return (
    <section className="rounded-xl border border-line bg-raised px-5 py-4">
      <div className="mb-3 flex items-center gap-2">
        <ShieldCheck size={14} className="text-ink-3" />
        <h2 className="text-[13px] font-medium text-ink-2">Resolution — UMA Optimistic Oracle</h2>
      </div>

      {resolution.phase === "AWAITING_PROPOSAL" && (
        <div>
          <p className="mb-3 text-[13px] leading-relaxed text-ink-2">
            Trading is closed. Anyone can propose the outcome by posting the proposal bond; undisputed proposals
            finalize after the liveness window.
          </p>
          {signedIn ? (
            <div className="flex gap-2">
              <Button size="sm" variant="yes" disabled={act.isPending} onClick={() => act.mutate({ kind: "propose", outcome: "YES" })}>
                Propose Yes
              </Button>
              <Button size="sm" variant="no" disabled={act.isPending} onClick={() => act.mutate({ kind: "propose", outcome: "NO" })}>
                Propose No
              </Button>
            </div>
          ) : (
            <p className="text-xs text-ink-3">connect a wallet to propose</p>
          )}
        </div>
      )}

      {(resolution.phase === "PROPOSED" || resolution.phase === "DISPUTED") && (
        <div>
          <div className="mb-3 flex flex-wrap items-center gap-2">
            <Badge tone={resolution.proposedOutcome === "YES" ? "yes" : "no"}>
              proposed: {resolution.proposedOutcome === "YES" ? "Yes" : "No"}
            </Badge>
            {livenessOpen ? (
              <span className="tnum text-xs text-ink-3">
                liveness ends in {Math.max(0, Math.ceil((livenessEnd - now) / 1000))}s
              </span>
            ) : (
              <span className="text-xs text-ink-3">liveness window over</span>
            )}
          </div>
          {signedIn && (
            <div className="flex gap-2">
              {livenessOpen ? (
                <Button size="sm" variant="ghost" disabled={act.isPending} onClick={() => act.mutate({ kind: "dispute" })}>
                  Dispute
                </Button>
              ) : (
                <Button size="sm" disabled={act.isPending} onClick={() => act.mutate({ kind: "resolve" })}>
                  {act.isPending ? <Spinner /> : null}
                  Resolve — write payouts
                </Button>
              )}
            </div>
          )}
        </div>
      )}

      {resolution.phase === "RESOLVED" && (
        <div className="flex flex-wrap items-center gap-2">
          <Badge tone={resolution.winningOutcome === "YES" ? "yes" : "no"}>
            resolved: {resolution.winningOutcome === "YES" ? "Yes wins" : "No wins"}
          </Badge>
          <span className="text-xs text-ink-3">winning shares redeem $1 each in Portfolio</span>
        </div>
      )}
      {resolution.phase === "DISPUTED" && (
        <p className="mt-2 text-xs text-ink-3">escalated to the DVM vote at {formatTime(new Date().toISOString())}</p>
      )}
    </section>
  );
}
