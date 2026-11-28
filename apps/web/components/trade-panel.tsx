"use client";

import { useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Minus, Plus } from "lucide-react";
import { toast } from "sonner";
import { getApiClient, isMockMode } from "@/lib/client";
import { actionError, approveCollateral, approvePositions, contractAddress } from "@/lib/chain-actions";
import { quoteBuy, quoteSell, shareUnits as toShareUnits, unitsToShares } from "@/lib/fees";
import { formatShares, formatUsd } from "@/lib/format";
import { buildOrder } from "@/lib/order-signing";
import type { Market } from "@/lib/types";
import { SIDE_BUY, SIDE_SELL, type Side } from "@/lib/types";
import { useWallet } from "@/lib/wallet";
import { Button, SegmentedControl, Spinner } from "./ui";

const SIZE_STEP = 10_000n; // 0.01 share in minor units, mirrors matcher SizeStep

/**
 * Trade composition and order signing. Prices are expressed in the traded
 * token's own cents — buying NO at 58¢ when YES is at 42¢. Fee math mirrors
 * the contract exactly so the max cost shown is the worst the user can pay.
 *
 * Input semantics follow the product convention: buys are denominated in
 * dollars (what you spend, shares derived and rounded down to the size step,
 * exact cost recomputed so the user never pays more than typed); sells are
 * denominated in shares (what you give up, capped at the owned position).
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
  const [buyDollarsInput, setBuyDollarsInput] = useState("10");
  const [sellSharesInput, setSellSharesInput] = useState("10");
  const { status, address, fundingAddress, sponsored, canSign, signOrder, sendCall, connect } = useWallet();
  const queryClient = useQueryClient();
  const api = getApiClient();
  const signedIn = status === "signed-in";
  const buying = side === SIDE_BUY;

  const { data: accounts } = useQuery({
    queryKey: ["positions", address],
    queryFn: () => api.positions(),
    enabled: signedIn,
  });

  // Shares of the traded outcome token available to sell: owned minus the
  // soft-reserved portion of open orders. undefined until positions load.
  const availableSellUnits = useMemo(() => {
    if (!accounts) return undefined;
    const account = accounts.find((a) => a.account.toLowerCase() === fundingAddress?.toLowerCase());
    const position = account?.positions.find((p) => p.marketId === market.marketId);
    if (!position) return 0n;
    const owned = BigInt(outcome === "YES" ? position.yesShares : position.noShares);
    const reserved = BigInt(outcome === "YES" ? position.reservedYesShares : position.reservedNoShares);
    return owned > reserved ? owned - reserved : 0n;
  }, [accounts, fundingAddress, market.marketId, outcome]);

  /**
   * Buy derivation: dollars → shares. The quote per share is tick/100 dollars,
   * so raw affordability is dollars × 100 / tick in integer minor units, floored
   * to the size step. The exact cost is recomputed from the rounded shares —
   * always ≤ the typed amount, never more.
   */
  const buyDerived = useMemo(() => {
    if (priceTick < 1 || priceTick > 99) return null;
    const dollars = Number(buyDollarsInput);
    if (!Number.isFinite(dollars) || dollars <= 0) return { shareUnits: 0n, tooSmall: false };
    const dollarUnits = BigInt(Math.round(dollars * 1e6));
    const raw = (dollarUnits * 100n) / BigInt(priceTick);
    const shareUnits = (raw / SIZE_STEP) * SIZE_STEP;
    return { shareUnits, tooSmall: shareUnits === 0n };
  }, [buyDollarsInput, priceTick]);

  /** Sell derivation: shares → units, quantized to the size step like signing does. */
  const sellDerived = useMemo(() => {
    const n = Number(sellSharesInput);
    if (!Number.isFinite(n) || n <= 0) return { shareUnits: 0n };
    return { shareUnits: toShareUnits(n) };
  }, [sellSharesInput]);

  const shareUnits = buying ? (buyDerived?.shareUnits ?? 0n) : sellDerived.shareUnits;
  const shares = unitsToShares(shareUnits);

  const exceedsPosition = !buying && availableSellUnits !== undefined && shareUnits > availableSellUnits;

  const breakdown = useMemo(() => {
    if (shareUnits === 0n || priceTick < 1 || priceTick > 99) return null;
    const yesTick = outcome === "YES" ? priceTick : 100 - priceTick;
    return buying
      ? quoteBuy(shareUnits, yesTick, outcome, market.feeRateBps)
      : quoteSell(shareUnits, yesTick, outcome, market.feeRateBps);
  }, [shareUnits, priceTick, outcome, buying, market.feeRateBps]);

  const valid =
    shareUnits > 0n &&
    priceTick >= 1 &&
    priceTick <= 99 &&
    market.status === "OPEN" &&
    !(buying && buyDerived?.tooSmall) &&
    !exceedsPosition;

  const place = useMutation({
    mutationFn: async () => {
      if (!fundingAddress) throw new Error("The funding account is still loading");
      const order = buildOrder({ market, outcome, side, shares, tokenTick: priceTick, maker: fundingAddress });
      if (!isMockMode()) {
        const owner = contractAddress(fundingAddress);
        const exchange = contractAddress(market.signingDomain.verifyingContract);
        if (buying) {
          const account = accounts?.find((a) => a.account.toLowerCase() === owner.toLowerCase());
          if (!account || !breakdown) throw new Error("Wallet balance is still loading");
          const reserved = BigInt(account.reservedCollateral);
          if (breakdown.maxCost + reserved > BigInt(account.collateral)) {
            throw new Error(`Not enough available MockUSD in your ${sponsored ? "trading wallet" : "connected wallet"}`);
          }
          await approveCollateral(sendCall, owner, contractAddress(market.tradeCollateral), exchange, breakdown.maxCost + reserved);
        } else {
          await approvePositions(sendCall, owner, contractAddress(market.ctf), exchange);
        }
      }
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
      void queryClient.invalidateQueries({ queryKey: ["orders", address] });
      void queryClient.invalidateQueries({ queryKey: ["positions", address] });
    },
    onError: (e) => {
      toast.error("Order rejected", { description: actionError(e) });
    },
  });

  const ctaLabel = `${buying ? "Buy" : "Sell"} ${outcome === "YES" ? "Yes" : "No"}`;
  // minimum dollar input that still yields one size step at the current price
  const minBuyDollars = priceTick / 10_000;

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

      {buying ? (
        <>
          <label className="mb-1 block text-[11px] font-medium tracking-wide text-ink-3 uppercase">Amount</label>
          <div className="relative mb-2">
            <input
              type="number"
              min={0}
              step="0.01"
              value={buyDollarsInput}
              onChange={(e) => setBuyDollarsInput(e.target.value)}
              className="tnum h-10 w-full rounded-lg border border-line bg-base px-3 pr-8 text-[15px] text-ink focus:border-accent/50 focus:outline-none"
            />
            <span className="pointer-events-none absolute top-1/2 right-3 -translate-y-1/2 text-xs text-ink-3">$</span>
          </div>
          <div className="mb-4 flex gap-1.5">
            {[1, 5, 20, 100].map((n) => (
              <button
                key={n}
                type="button"
                onClick={() => setBuyDollarsInput(String(n))}
                className={`pressable h-7 flex-1 rounded-md border text-xs ${
                  Number(buyDollarsInput) === n
                    ? "border-accent/50 bg-accent-soft text-accent-hover"
                    : "border-line bg-base text-ink-2 hover:text-ink"
                }`}
              >
                ${n}
              </button>
            ))}
          </div>
        </>
      ) : (
        <>
          <div className="mb-1 flex items-baseline justify-between">
            <label className="block text-[11px] font-medium tracking-wide text-ink-3 uppercase">Shares</label>
            {availableSellUnits !== undefined && (
              <span className="tnum text-[11px] text-ink-3">
                own {formatShares(availableSellUnits)} {outcome === "YES" ? "Yes" : "No"}
              </span>
            )}
          </div>
          <input
            type="number"
            min={0}
            step="0.01"
            value={sellSharesInput}
            onChange={(e) => setSellSharesInput(e.target.value)}
            className={`tnum mb-2 h-10 w-full rounded-lg border bg-base px-3 text-[15px] text-ink focus:outline-none ${
              exceedsPosition ? "border-no/60 focus:border-no/70" : "border-line focus:border-accent/50"
            }`}
          />
          <div className="mb-4 flex gap-1.5">
            {[25, 50, 75, 100].map((pct) => (
              <button
                key={pct}
                type="button"
                disabled={availableSellUnits === undefined || availableSellUnits === 0n}
                onClick={() => {
                  if (availableSellUnits === undefined) return;
                  const units = ((availableSellUnits * BigInt(pct)) / 100n / SIZE_STEP) * SIZE_STEP;
                  setSellSharesInput(unitsToShares(units).toString());
                }}
                className="pressable h-7 flex-1 rounded-md border border-line bg-base text-xs text-ink-2 hover:text-ink disabled:opacity-40"
              >
                {pct === 100 ? "Max" : `${pct}%`}
              </button>
            ))}
          </div>
        </>
      )}

      {buying && buyDerived?.tooSmall && (
        <p className="tnum mb-3 text-[11px] text-ink-3">
          below one size step — min ${minBuyDollars} at {priceTick}¢
        </p>
      )}
      {exceedsPosition && (
        <p className="mb-3 text-[11px] text-no">
          exceeds your {formatShares(availableSellUnits ?? 0n)} {outcome === "YES" ? "Yes" : "No"} position
        </p>
      )}

      <dl className="mb-4 space-y-1.5 border-t border-line pt-3 text-[13px]">
        {buying && (
          <div className="flex justify-between">
            <dt className="text-ink-3">Shares</dt>
            <dd className="tnum text-ink">{shareUnits > 0n ? formatShares(shareUnits) : "—"}</dd>
          </div>
        )}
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
        {buying && shareUnits > 0n && (
          <div className="flex justify-between">
            <dt className="text-ink-3">To win if right</dt>
            <dd className="tnum text-yes">{formatUsd(shareUnits)}</dd>
          </div>
        )}
      </dl>

      {signedIn && canSign ? (
        <Button
          variant={outcome === "YES" ? "yes" : "no"}
          size="lg"
          className="w-full"
          disabled={!valid || place.isPending || !fundingAddress}
          onClick={() => place.mutate()}
        >
          {place.isPending ? <Spinner /> : null}
          {market.status !== "OPEN" ? "Market closed" : place.isPending ? "Sign & submit…" : ctaLabel}
        </Button>
      ) : (
        <Button size="lg" className="w-full" onClick={connect} disabled={status === "restoring" || status === "signing-in" || status === "connecting"}>
          Connect wallet to trade
        </Button>
      )}
      <p className="mt-2.5 text-center text-[11px] leading-relaxed text-ink-3">
        {isMockMode() ? "GTC orders rest until market close." : sponsored
          ? "Trading wallet. The relayer pays gas for approvals; you only sign."
          : "Direct wallet. An approval transaction, if needed, costs ETH."}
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
