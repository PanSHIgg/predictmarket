"use client";

import { useId, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowUpRight } from "lucide-react";
import Link from "next/link";
import { toast } from "sonner";
import { getApiClient, isMockMode } from "@/lib/client";
import { formatAmount, formatShares, formatUsd, shortAddress } from "@/lib/format";
import { marketResolution } from "@/lib/market-entry";
import { freeBalance, getPositionOps, mergeablePairs } from "@/lib/position-ops";
import type { Market } from "@/lib/types";
import { useWallet } from "@/lib/wallet";
import { Badge, Button, Skeleton, Spinner } from "./ui";

type PositionAction = { kind: "split" | "merge"; units: bigint } | { kind: "redeem" };

export function MarketPositions({ market }: { market: Market }) {
  const { status, address } = useWallet();
  const signedIn = status === "signed-in";
  const api = getApiClient();
  const queryClient = useQueryClient();
  const accounts = useQuery({ queryKey: ["positions", address], queryFn: () => api.positions(), enabled: signedIn });
  const wallet = accounts.data?.find((a) => a.accountKind === "EOA" && a.account.toLowerCase() === address?.toLowerCase());
  const position = wallet?.positions.find((p) => p.marketId === market.marketId);
  const collateral = wallet ? freeBalance(wallet.collateral, wallet.reservedCollateral) : 0n;
  const pairs = mergeablePairs(position);
  const demo = isMockMode();
  const resolved = marketResolution(market).phase === "RESOLVED";
  const ready = demo && signedIn && !!wallet && !accounts.isError;
  const reserved = !!position && (BigInt(position.reservedYesShares) > 0n || BigInt(position.reservedNoShares) > 0n);

  const action = useMutation({
    mutationFn: async (action: PositionAction) => {
      const ops = getPositionOps();
      if (action.kind === "redeem") return ops.redeem(market);
      await ops[action.kind](market, action.units);
      return action.units;
    },
    onSuccess: (amount, action) => {
      if (action.kind === "split") {
        toast.success("Position split", { description: `Added ${formatShares(amount)} Yes and ${formatShares(amount)} No shares.` });
      } else if (action.kind === "merge") {
        toast.success("Shares merged", { description: `${formatUsd(amount)} returned to your collateral balance.` });
      } else {
        toast.success("Payout redeemed", { description: `${formatUsd(amount)} returned to your collateral balance.` });
      }
      return queryClient.invalidateQueries({ queryKey: ["positions"] });
    },
    onError: (e) => toast.error("Position action failed", { description: e instanceof Error ? e.message : "unknown error" }),
  });

  return (
    <div className="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.1fr)]">
      <section className="min-w-0 overflow-hidden rounded-xl border border-line bg-raised">
        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-line px-5 py-4">
          <h2 className="font-semibold text-ink">Your shares</h2>
          <Link href="/portfolio" className="inline-flex items-center gap-1.5 text-xs font-medium text-accent-hover hover:text-ink">
            Portfolio <ArrowUpRight size={13} aria-hidden />
          </Link>
        </div>
        {!signedIn ? (
          <p className="p-5 text-sm text-ink-2">Sign in from the header to view your balances for this market.</p>
        ) : accounts.isLoading ? (
          <Skeleton className="m-5 h-24" />
        ) : accounts.isError ? (
          <div role="alert" className="p-5 text-sm text-ink-2">
            Balances could not load.
            <Button className="ml-2" size="sm" variant="outline" onClick={() => accounts.refetch()}>Retry</Button>
          </div>
        ) : !accounts.data?.length ? (
          <p className="p-5 text-sm text-ink-2">No funding accounts found.</p>
        ) : (
          <div className="divide-y divide-line">
            {accounts.data.map((account) => {
              const shares = account.positions.find((p) => p.marketId === market.marketId);
              return (
                <div key={account.account} className="p-5">
                  <div className="mb-3 flex flex-wrap items-center gap-2">
                    <Badge>{account.accountKind === "EOA" ? "Wallet" : "Smart account"}</Badge>
                    <span className="tnum text-xs text-ink-2">{shortAddress(account.account)}</span>
                    {shares?.redeemable && <Badge tone="yes">Payout available</Badge>}
                  </div>
                  <dl className="grid grid-cols-2 gap-4">
                    <Holding label="Yes shares" value={shares?.yesShares ?? "0"} reserved={shares?.reservedYesShares} tone="text-yes" />
                    <Holding label="No shares" value={shares?.noShares ?? "0"} reserved={shares?.reservedNoShares} tone="text-no" />
                  </dl>
                </div>
              );
            })}
          </div>
        )}
      </section>

      <section className="min-w-0 rounded-xl border border-line bg-raised">
        <div className="border-b border-line px-5 py-4">
          <div className="flex flex-wrap items-center gap-2">
            <h2 className="font-semibold text-ink">Position tools</h2>
            <Badge tone={demo ? "warn" : "neutral"}>{demo ? "Demo" : "Read only"}</Badge>
          </div>
          {!demo && <p className="mt-2 text-sm text-ink-2">Balances come from the API. Wallet transactions for these tools are not connected in this app.</p>}
        </div>
        <div className="divide-y divide-line">
          <div className="p-5">
            <h3 className="font-medium text-ink">Split collateral</h3>
            <p className="mt-1 text-sm text-ink-2">Lock $1 of collateral to create one Yes and one No share.</p>
            {ready && !resolved && (
              <AmountAction label="Collateral to split" submit="Split" suffix="$" limit={collateral} available={`${formatUsd(collateral)} available`} pending={action.isPending} onSubmit={(units) => action.mutate({ kind: "split", units })} />
            )}
          </div>
          <div className="p-5">
            <h3 className="font-medium text-ink">Merge shares</h3>
            <p className="mt-1 text-sm text-ink-2">Return one Yes and one No share to unlock $1 of collateral.</p>
            {ready && (
              <AmountAction label="Pairs to merge" submit="Merge" suffix="pairs" limit={pairs} available={`${formatAmount(pairs, 6)} unreserved pairs`} pending={action.isPending} onSubmit={(units) => action.mutate({ kind: "merge", units })} />
            )}
          </div>
          <div className="p-5">
            <h3 className="font-medium text-ink">Redeem payout</h3>
            <p className="mt-1 text-sm text-ink-2">
              {!resolved ? "Available once the oracle publishes payouts." : reserved ? "Wait for reserved shares to clear before redeeming." : "Claim the payout for your settled position."}
            </p>
            {ready && resolved && position?.redeemable && !reserved && (
              <Button className="mt-3" variant="yes" disabled={action.isPending} onClick={() => action.mutate({ kind: "redeem" })}>
                {action.isPending && action.variables?.kind === "redeem" && <Spinner />} Redeem
              </Button>
            )}
            {ready && resolved && !position?.redeemable && <p className="mt-1 text-xs text-ink-2">No payout available for this wallet.</p>}
          </div>
        </div>
      </section>
    </div>
  );
}

function Holding({ label, value, reserved, tone }: { label: string; value: string; reserved?: string; tone: string }) {
  return (
    <div className="min-w-0">
      <dt className="text-xs text-ink-2">{label}</dt>
      <dd className={`tnum mt-1 text-2xl wrap-anywhere ${tone}`}>{formatShares(value)}</dd>
      {reserved && BigInt(reserved) > 0n && <dd className="text-xs text-ink-2">{formatShares(reserved)} reserved</dd>}
    </div>
  );
}

function AmountAction({ label, submit, suffix, limit, available, pending, onSubmit }: {
  label: string; submit: string; suffix: string; limit: bigint; available: string; pending: boolean;
  onSubmit: (units: bigint) => void;
}) {
  const [input, setInput] = useState("");
  const id = useId();
  const validFormat = /^(?:\d{1,24}(?:\.\d{0,6})?|\.\d{1,6})$/.test(input);
  const [whole, fraction = ""] = input.split(".");
  const units = validFormat ? BigInt(whole || "0") * 1_000_000n + BigInt(fraction.padEnd(6, "0")) : 0n;
  const error = input && (!validFormat || units === 0n)
    ? "Enter a positive amount with up to six decimals."
    : units > limit ? "Amount exceeds the available balance." : "";
  return (
    <form className="mt-3" onSubmit={(e) => {
      e.preventDefault();
      if (!pending && units > 0n && units <= limit) onSubmit(units);
    }}>
      <div className="mb-1.5 flex flex-wrap items-baseline justify-between gap-x-2 gap-y-1 text-xs">
        <label htmlFor={id} className="text-ink-2">{label}</label>
        <span id={`${id}-available`} className="tnum text-ink-2">{available}</span>
      </div>
      <div className="flex items-center gap-2">
        <div className="relative min-w-0 flex-1">
          <input
            id={id}
            type="text"
            inputMode="decimal"
            maxLength={31}
            placeholder="0"
            value={input}
            disabled={limit === 0n || pending}
            aria-invalid={!!error}
            aria-describedby={`${id}-available${error ? ` ${id}-error` : ""}`}
            onChange={(e) => setInput(e.target.value.trim())}
            className="tnum h-11 w-full rounded-md border border-line-strong bg-base px-3 pr-12 text-sm text-ink disabled:opacity-50"
          />
          <span className="pointer-events-none absolute inset-y-0 right-3 grid place-items-center text-xs text-ink-2">{suffix}</span>
        </div>
        <Button size="lg" variant="outline" type="submit" disabled={pending || units <= 0n || units > limit}>{submit}</Button>
      </div>
      {error && <p id={`${id}-error`} className="mt-1.5 text-xs text-no">{error}</p>}
    </form>
  );
}
