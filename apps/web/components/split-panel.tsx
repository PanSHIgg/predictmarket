"use client";

import { useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { getApiClient } from "@/lib/client";
import { formatUsd } from "@/lib/format";
import { getPositionOps } from "@/lib/position-ops";
import type { Market } from "@/lib/types";
import { useWallet } from "@/lib/wallet";
import { Button, Spinner } from "./ui";

/**
 * Collateral split: lock MockUSD and receive one YES plus one NO per dollar.
 * A power-user operation — ordinary trading never needs it because the MINT
 * settlement path splits atomically inside matched orders — so it lives as a
 * quiet secondary panel rather than competing with the trade ticket.
 */
export function SplitPanel({ market }: { market: Market }) {
  const [input, setInput] = useState("10");
  const { status } = useWallet();
  const signedIn = status === "signed-in";
  const api = getApiClient();
  const queryClient = useQueryClient();
  const { data: accounts } = useQuery({ queryKey: ["positions"], queryFn: () => api.positions(), enabled: signedIn });
  const collateral = accounts?.[0] ? BigInt(accounts[0].collateral) : undefined;

  const amountUnits = useMemo(() => {
    const n = Number(input);
    if (!Number.isFinite(n) || n <= 0) return 0n;
    return BigInt(Math.round(n * 1e6));
  }, [input]);

  const exceeds = collateral !== undefined && amountUnits > collateral;

  const split = useMutation({
    mutationFn: async () => {
      await getPositionOps().split(market, amountUnits);
    },
    onSuccess: () => {
      toast.success("Position split", {
        description: `+${formatUsd(amountUnits)} worth of Yes and No shares each — see Portfolio.`,
      });
      queryClient.invalidateQueries({ queryKey: ["positions"] });
    },
    onError: (e) => toast.error("Split failed", { description: e instanceof Error ? e.message : "unknown error" }),
  });

  if (!signedIn) return null;

  return (
    <section className="rounded-xl border border-line bg-raised px-5 py-4">
      <div className="mb-3 flex items-baseline justify-between">
        <h2 className="text-[13px] font-medium text-ink-2">Split collateral</h2>
        {collateral !== undefined && <span className="tnum text-[11px] text-ink-3">{formatUsd(collateral)} available</span>}
      </div>
      <div className="flex items-stretch gap-2">
        <div className="relative flex-1">
          <input
            type="number"
            min={0}
            step="0.01"
            value={input}
            onChange={(e) => setInput(e.target.value)}
            className={`tnum h-9 w-full rounded-lg border bg-base px-3 pr-7 text-[13px] text-ink focus:outline-none ${
              exceeds ? "border-no/60 focus:border-no/70" : "border-line focus:border-accent/50"
            }`}
          />
          <span className="pointer-events-none absolute top-1/2 right-2.5 -translate-y-1/2 text-[11px] text-ink-3">$</span>
        </div>
        <Button
          size="sm"
          variant="ghost"
          disabled={amountUnits === 0n || exceeds || split.isPending}
          onClick={() => split.mutate()}
          className="h-9"
        >
          {split.isPending ? <Spinner /> : null}
          Split
        </Button>
      </div>
      <p className="tnum mt-2 text-[11px] leading-relaxed text-ink-3">
        {amountUnits > 0n ? (
          <>
            {formatUsd(amountUnits)} → <span className="text-yes">+{formatUsd(amountUnits).slice(1)} Yes</span>{" "}
            <span className="text-no">+{formatUsd(amountUnits).slice(1)} No</span> · reversible via merge
          </>
        ) : (
          "every $1 becomes 1 Yes + 1 No share of this market"
        )}
      </p>
      {exceeds && <p className="mt-1 text-[11px] text-no">exceeds your collateral</p>}
    </section>
  );
}
