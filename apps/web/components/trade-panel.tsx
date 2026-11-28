"use client";

import { useMemo, useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Minus, Plus } from "lucide-react";
import { toast } from "sonner";
import { getApiClient } from "@/lib/client";
import { quoteBuy, quoteSell, shareUnits, tradedTokenTick } from "@/lib/fees";
import { formatUsd } from "@/lib/format";
import { buildOrder } from "@/lib/order-signing";
import type { Market } from "@/lib/types";
import { SIDE_BUY, SIDE_SELL, type Side } from "@/lib/types";
import { useWallet } from "@/lib/wallet";
import { Button, SegmentedControl, Spinner } from "./ui";

/**
 * Trade composition and order signing. Prices are expressed in the traded
 * token's own cents — buying NO at 58¢ when YES is at 42¢. Fee math mirrors
 * the contract exactly so the max cost shown is the worst the user can pay.
 */
export function TradePanel({
  market,
  outcome,
  onOutcomeChange,
  priceTick,
  onPriceChange,
}: {
  market: Market;
  outcome: "YES" | "NO";
  onOutcomeChange: (o: "YES" | "NO") => void;
  priceTick: number;
  onPriceChange: (tick: number) => void;
}) {
  const [side, setSide] = useState<Side>(SIDE_BUY);
  const [sharesInput, setSharesInput] = useState("10");
  const { status, address, signOrder, connect } = useWallet();
  const queryClient = useQueryClient();
  const api = getApiClient();

  const shares = useMemo(() => {
    const n = Number(sharesInput);
    return Number.isFinite(n) && n > 0 ? n : 0;
  }, [sharesInput]);

  const breakdown = useMemo(() => {
    if (!shares || priceTick < 1 || priceTick > 99) return null;
    const sUnits = shareUnits(shares);
    const yesTick = outcome === "YES" ? priceTick : 100 - priceTick;
    return side === SIDE_BUY
      ? quoteBuy(sUnits, yesTick, outcome, market.feeRateBps)
      : quoteSell(sUnits, yesTick, outcome, market.feeRateBps);
  }, [shares, priceTick, outcome, side, market.feeRateBps]);

  const valid = shares > 0 && priceTick >= 1 && priceTick <= 99 && market.status === "OPEN";

  const place = useMutation({
    mutationFn: async () => {
      if (!address) throw new Error("wallet not connected");
      const order = buildOrder({ market, outcome, side, shares, tokenTick: priceTick, maker: address });
      const signature = await signOrder(order, market.signingDomain);
      return api.placeOrder({ marketId: market.marketId, timeInForce: "GTC", order, signature });
    },
    onSuccess: (result) => {
      const matchedUnits = BigInt(result.matchedShares);
      toast.success(matchedUnits > 0n ? "Order matched — settling on-chain" : "Order resting in the book", {
        description:
          matchedUnits > 0n
            ? "Execution continues in the background; watch Portfolio for confirmation."
            : "It will rest at your limit price until close or cancellation.",
      });
      queryClient.invalidateQueries({ queryKey: ["orders"] });
      queryClient.invalidateQueries({ queryKey: ["positions"] });
      queryClient.invalidateQueries({ queryKey: ["book"] });
    },
    onError: (e) => {
      toast.error("Order rejected", { description: e instanceof Error ? e.message : "unknown error" });
    },
  });

  const buying = side === SIDE_BUY;
  const ctaLabel = `${buying ? "Buy" : "Sell"} ${outcome === "YES" ? "Yes" : "No"}`;
  const signedIn = status === "signed-in";

  return (
    <section className="rounded-xl border border-line bg-raised p-4">
      <div className="mb-3 grid grid-cols-2 gap-2">
        <SegmentedControl
          options={[
            { value: "YES", label: "Yes" },
            { value: "NO", label: "No" },
          ]}
          value={outcome}
          onChange={onOutcomeChange}
          tone={(v) => (v === "YES" ? "yes" : "no")}
        />
        <SegmentedControl<"buy" | "sell">
          options={[
            { value: "buy", label: "Buy" },
            { value: "sell", label: "Sell" },
          ]}
          value={buying ? "buy" : "sell"}
          onChange={(v) => setSide(v === "buy" ? SIDE_BUY : SIDE_SELL)}
        />
      </div>

      <label className="mb-1 block text-[11px] font-medium tracking-wide text-ink-3 uppercase">
        Limit price
      </label>
      <div className="mb-3 flex items-stretch gap-1.5">
        <StepperButton dir={-1} onClick={() => onPriceChange(Math.max(1, priceTick - 1))} />
        <div className="relative flex-1">
          <input
            type="number"
            min={1}
            max={99}
            value={priceTick}
            onChange={(e) => {
              const n = Math.round(Number(e.target.value));
              if (Number.isFinite(n)) onPriceChange(Math.min(99, Math.max(1, n)));
            }}
            className="tnum h-10 w-full rounded-lg border border-line bg-base px-3 text-center text-[15px] text-ink focus:border-accent/50 focus:outline-none"
          />
          <span className="pointer-events-none absolute top-1/2 right-3 -translate-y-1/2 text-xs text-ink-3">¢</span>
        </div>
        <StepperButton dir={1} onClick={() => onPriceChange(Math.min(99, priceTick + 1))} />
      </div>

      <label className="mb-1 block text-[11px] font-medium tracking-wide text-ink-3 uppercase">Shares</label>
      <input
        type="number"
        min={0}
        step="0.01"
        value={sharesInput}
        onChange={(e) => setSharesInput(e.target.value)}
        className="tnum mb-2 h-10 w-full rounded-lg border border-line bg-base px-3 text-[15px] text-ink focus:border-accent/50 focus:outline-none"
      />
      <div className="mb-4 flex gap-1.5">
        {[5, 10, 25, 100].map((n) => (
          <button
            key={n}
            type="button"
            onClick={() => setSharesInput(String(n))}
            className={`pressable h-7 flex-1 rounded-md border text-xs ${
              Number(sharesInput) === n
                ? "border-accent/50 bg-accent-soft text-accent-hover"
                : "border-line bg-base text-ink-2 hover:text-ink"
            }`}
          >
            {n}
          </button>
        ))}
      </div>

      <dl className="mb-4 space-y-1.5 border-t border-line pt-3 text-[13px]">
        <div className="flex justify-between">
          <dt className="text-ink-3">{buying ? "Cost" : "Proceeds"}</dt>
          <dd className="tnum text-ink">{breakdown ? formatUsd(breakdown.quote) : "—"}</dd>
        </div>
        <div className="flex justify-between">
          <dt className="text-ink-3">Est. fee ({(market.feeRateBps / 100).toFixed(0)}%)</dt>
          <dd className="tnum text-ink">{breakdown ? formatUsd(breakdown.estimatedFee) : "—"}</dd>
        </div>
        <div className="flex justify-between font-medium">
          <dt className="text-ink-2">{buying ? "Max cost" : "Min receive"}</dt>
          <dd className="tnum text-ink">{breakdown ? formatUsd(breakdown.maxCost) : "—"}</dd>
        </div>
      </dl>

      {signedIn ? (
        <Button
          variant={outcome === "YES" ? "yes" : "no"}
          size="lg"
          className="w-full"
          disabled={!valid || place.isPending}
          onClick={() => place.mutate()}
        >
          {place.isPending ? <Spinner /> : null}
          {market.status !== "OPEN" ? "Market closed" : place.isPending ? "Sign & submit…" : ctaLabel}
        </Button>
      ) : (
        <Button size="lg" className="w-full" onClick={connect}>
          Connect wallet to trade
        </Button>
      )}
      <p className="mt-2.5 text-center text-[11px] leading-relaxed text-ink-3">
        GTC · rests until market close · signed with your wallet,
        <br />
        settled on-chain — never custodied
      </p>
    </section>
  );
}

function StepperButton({ dir, onClick }: { dir: 1 | -1; onClick: () => void }) {
  return (
    <button
      type="button"
      onClick={onClick}
      className="pressable hoverable flex w-10 items-center justify-center rounded-lg border border-line bg-base text-ink-2"
      aria-label={dir === 1 ? "increase price" : "decrease price"}
    >
      {dir === 1 ? <Plus size={14} /> : <Minus size={14} />}
    </button>
  );
}
