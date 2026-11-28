"use client";

import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowUpRight } from "lucide-react";
import Link from "next/link";
import { toast } from "sonner";
import { isLocalChain } from "@/lib/chain";
import { actionError, contractAddress } from "@/lib/chain-actions";
import { isMockMode } from "@/lib/client";
import { formatTime, formatUsd } from "@/lib/format";
import { eventHref, marketResolution, resolutionLabel } from "@/lib/market-entry";
import { mockDispute, mockPropose, mockResolve } from "@/lib/mock-api";
import { readOracle, savedVote, submitOracleAction, type OracleAction, type OracleOutcome } from "@/lib/oracle-ops";
import type { Market, MarketEvent } from "@/lib/types";
import { useWallet } from "@/lib/wallet";
import { Badge, Button, Spinner } from "./ui";

export function ResolutionPanel({ market, event }: { market: Market; event: MarketEvent }) {
  const resolution = marketResolution(market);
  const { status, canSign, address, sponsored, sendCall } = useWallet();
  const signedIn = status === "signed-in";
  const queryClient = useQueryClient();
  const demo = isMockMode();
  const [now, setNow] = useState(() => Date.now());
  const phase = resolution.phase;
  const livenessEnd = resolution.livenessEndsAt ? Date.parse(resolution.livenessEndsAt) : 0;
  const oracle = useQuery({
    queryKey: ["oracle", market.marketId, address],
    queryFn: () => readOracle(market, address ? contractAddress(address) : undefined),
    enabled: !demo && phase !== "TRADING" && phase !== "RESOLVED",
    refetchInterval: 3000,
  });
  const info = oracle.data;
  const livenessOpen = phase === "PROPOSED" && (demo ? livenessEnd > now : !!info?.canChallenge);
  const finalizable = event.finalizableAt && Date.parse(event.finalizableAt) <= Number(info?.timestamp ?? 0n) * 1000;
  useEffect(() => {
    if (!demo || !livenessOpen) return;
    const timer = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(timer);
  }, [demo, livenessOpen]);

  const act = useMutation({
    mutationFn: async (action: OracleAction) => {
      if (!demo) {
        if (sponsored) throw new Error("Oracle calls require explicit Direct mode on this deployment");
        await submitOracleAction(sendCall, contractAddress(address ?? undefined), market, event, action);
      } else if (action.kind === "propose" && action.outcome !== "UNKNOWN") {
        mockPropose(market, action.outcome);
      } else if (action.kind === "dispute") {
        mockDispute(market);
      } else if (action.kind === "resolve") {
        mockResolve(market);
      }
    },
    onSuccess: (_, action) => {
      const msgs = {
        propose: "Outcome proposed",
        dispute: "Dispute submitted",
        resolve: "Oracle update confirmed",
        commit: "Vote commitment confirmed",
        reveal: "Vote revealed",
        process: "DVM rounds processed",
        finalize: "Event payouts published",
      } as const;
      toast.success(msgs[action.kind]);
      return Promise.all([
        queryClient.invalidateQueries({ queryKey: ["event", market.eventId] }),
        queryClient.invalidateQueries({ queryKey: ["events"] }),
        queryClient.invalidateQueries({ queryKey: ["positions"] }),
        queryClient.invalidateQueries({ queryKey: ["oracle", market.marketId] }),
      ]);
    },
    onError: (e) => toast.error("Resolution action failed", { description: actionError(e) }),
  });

  const step = phase === "TRADING" ? 0 : phase === "RESOLVED" ? 2 : 1;
  const paused = resolution.paused || info?.question.paused;
  const canAct = signedIn && canSign && !paused && (demo || (!sponsored && isLocalChain && !!info));
  const options: OracleOutcome[] = !demo && market.kind === "BINARY" ? ["YES", "NO", "UNKNOWN"] : ["YES", "NO"];
  const resolveLabel = market.kind === "NEGRISK" ? "Report option outcome" : "Publish payout";

  return (
    <section className="min-w-0 rounded-xl border border-line bg-raised">
      <div className="p-5">
        <div className="mb-2 flex flex-wrap items-center gap-2">
          <p className="text-xs font-medium text-ink-2">UMA Optimistic Oracle</p>
          <Badge tone={demo || paused ? "warn" : "neutral"}>{demo ? "Demo" : paused ? "Paused" : "On-chain"}</Badge>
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
        {paused && <p role="status">The oracle administrator has paused this question.</p>}
        {!demo && sponsored && signedIn && step === 1 && (
          <p className="rounded-md border border-line px-3 py-2 text-xs">
            This deployment does not sponsor UMA calls. To send an oracle transaction yourself, choose Direct in the wallet menu; your wallet pays gas.
          </p>
        )}
        {oracle.isError && step === 1 && <p role="alert">Could not read the current oracle request. <button className="underline" onClick={() => void oracle.refetch()}>Retry</button></p>}
        {act.isPending && <p role="status" className="flex items-center gap-2"><Spinner /> Confirm in your wallet and wait for indexing.</p>}
        {phase === "TRADING" && <p>Proposals open after trading closes. A challenge window then gives participants time to dispute the proposed outcome.</p>}

        {phase === "AWAITING_PROPOSAL" && (
          <>
            <p>Trading has closed. A participant can post a bond to propose the outcome.</p>
            {canAct && (demo || info?.canPropose) && (
              <div className="flex flex-wrap gap-2">
                {options.map((outcome) => (
                  <Button key={outcome} variant={outcome === "YES" ? "yes" : outcome === "NO" ? "no" : "outline"}
                    disabled={act.isPending} onClick={() => act.mutate({ kind: "propose", outcome })}>
                    Propose {outcome === "YES" ? "Yes" : outcome === "NO" ? "No" : "50 / 50"}
                  </Button>
                ))}
              </div>
            )}
          </>
        )}

        {phase === "PROPOSED" && (
          <>
            {resolution.proposedOutcome && <p>Proposed outcome: <strong className="text-ink">{resolution.proposedOutcome}</strong></p>}
            <p>{livenessOpen ? (demo ? `Challenge window: ${Math.ceil((livenessEnd - now) / 1000)}s remaining.` : `Challenge window ends ${formatTime(resolution.livenessEndsAt!)}.`) : livenessEnd > 0 ? "The challenge window has ended." : "Waiting for the challenge window timestamp."}</p>
            {canAct && (livenessOpen || (demo ? livenessEnd > 0 : info?.ready)) && (
              <Button variant={livenessOpen ? "outline" : "primary"} disabled={act.isPending} onClick={() => act.mutate({ kind: livenessOpen ? "dispute" : "resolve" })}>
                {livenessOpen ? "Dispute outcome" : resolveLabel}
              </Button>
            )}
          </>
        )}

        {phase === "DISPUTED" && (
          <>
            <p>The optimistic proposal was challenged. The DVM determines the outcome.</p>
            {info?.ready && canAct && (
              <Button disabled={act.isPending} onClick={() => act.mutate({ kind: "resolve" })}>{resolveLabel}</Button>
            )}
            {!info?.ready && info?.dvm && (
              <DvmControls dvm={info.dvm} canAct={canAct && !act.isPending} options={options} onAction={act.mutate} />
            )}
          </>
        )}
        {phase === "AWAITING_FINALIZATION" && <p>This option has been reported. The event must finalize as a whole before shares can be redeemed.</p>}
        {event.kind === "NEGRISK" && event.reportedOutcomes !== undefined && (
          <p className="tnum text-xs">{event.reportedOutcomes} / {event.totalOutcomes ?? event.markets.length} outcome reports recorded</p>
        )}
        {phase === "AWAITING_FINALIZATION" && event.reportedWinners !== undefined && event.reportedWinners !== 1 && (
          <p>Finalization requires exactly one Yes report. Conflicting reports need an administrator to review them.</p>
        )}
        {phase === "AWAITING_FINALIZATION" && event.finalizableAt && (
          <>
            {!finalizable && <p>Finalization opens {formatTime(event.finalizableAt)}.</p>}
            {canAct && <Button disabled={act.isPending || !finalizable} onClick={() => act.mutate({ kind: "finalize" })}>Finalize event</Button>}
          </>
        )}
        {info && (phase === "AWAITING_PROPOSAL" || livenessOpen) && (
          <p className="text-xs">Required bond and oracle fee: <strong className="tnum text-ink">{formatUsd(info.bond)} MockUSD</strong>. First use may require approval.</p>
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
          : !signedIn || !canSign ? <p className="border-t border-line pt-3 text-xs">Connect a wallet to submit oracle transactions. Voting requires staked UMA.</p> : null)}
      </div>
    </section>
  );
}

function DvmControls({ dvm, canAct, options, onAction }: {
  dvm: NonNullable<Awaited<ReturnType<typeof readOracle>>["dvm"]>;
  canAct: boolean;
  options: OracleOutcome[];
  onAction: (action: OracleAction) => void;
}) {
  const vote = savedVote(dvm);
  const active = dvm.status === 1;
  return (
    <div className="space-y-2 border-t border-line pt-3">
      <h3 className="font-medium text-ink">UMA vote</h3>
      <p>{active ? `Round ${dvm.round}: ${dvm.phase === 0 ? "commit" : "reveal"} phase.` : dvm.status === 3 ? `Voting scheduled for round ${dvm.lastVotingRound}.` : "Waiting for the DVM result."}</p>
      {active && dvm.stake === 0n && <p className="text-xs">Only a staked UMA voter can participate.</p>}
      {active && dvm.stake > 0n && (
        dvm.phase === 0 ? (
          vote?.committed ? <p>Vote committed. Return in the reveal phase using this browser.</p> :
            <div className="flex flex-wrap gap-2">
              {(vote ? [vote.outcome] : options).map((outcome) => (
                <Button key={outcome} variant="outline" disabled={!canAct}
                  onClick={() => onAction({ kind: "commit", outcome })}>
                  Commit {outcome === "UNKNOWN" ? "50 / 50" : outcome}
                </Button>
              ))}
            </div>
        ) : vote?.revealed ? <p>Vote revealed.</p> : vote
          ? <Button disabled={!canAct} onClick={() => onAction({ kind: "reveal" })}>Reveal vote</Button>
          : <p>No vote for this round is saved in this browser.</p>
      )}
      {active && dvm.phase === 0 && dvm.stake > 0n && <p className="text-xs">The reveal secret stays in this browser. Do not clear site data before revealing.</p>}
      {dvm.status === 2 && <Button variant="outline" disabled={!canAct} onClick={() => onAction({ kind: "process" })}>Process DVM result</Button>}
    </div>
  );
}
