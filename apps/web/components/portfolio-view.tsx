"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useState } from "react";
import { toast } from "sonner";
import { getApiClient } from "@/lib/client";
import { formatProb, formatShares, formatTick, formatUsd, shortAddress, shortHash } from "@/lib/format";
import { getPositionOps } from "@/lib/position-ops";
import { SIDE_BUY, type Fill, type Market, type Position } from "@/lib/types";
import { useWallet } from "@/lib/wallet";
import { Badge, Button, SegmentedControl, Skeleton, Spinner } from "./ui";

type Tab = "positions" | "orders" | "fills";

/**
 * Portfolio: confirmed on-chain positions, open orders, and fill history,
 * plus the funding-account panel. EOA and smart-account balances are never
 * merged — they are separate funding sources by design.
 */
export function PortfolioView() {
  const { status, connect } = useWallet();
  const signedIn = status === "signed-in";
  const [tab, setTab] = useState<Tab>("positions");

  if (!signedIn) {
    return (
      <div className="mx-auto mt-24 max-w-sm text-center">
        <h1 className="mb-2 text-xl font-semibold text-ink">Portfolio</h1>
        <p className="mb-5 text-sm text-ink-2">Connect and sign in with your wallet to see positions, orders and fills.</p>
        <Button onClick={connect}>Connect wallet</Button>
      </div>
    );
  }

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-xl font-semibold tracking-tight text-ink">Portfolio</h1>
        <SegmentedControl<Tab>
          className="w-72"
          options={[
            { value: "positions", label: "Positions" },
            { value: "orders", label: "Orders" },
            { value: "fills", label: "Fills" },
          ]}
          value={tab}
          onChange={setTab}
        />
      </div>

      <AccountStrip />

      {tab === "positions" && <PositionsTable />}
      {tab === "orders" && <OrdersTable />}
      {tab === "fills" && <FillsTable />}
    </div>
  );
}

function AccountStrip() {
  const api = getApiClient();
  const { data: wallet } = useQuery({ queryKey: ["wallet-info"], queryFn: () => api.walletInfo() });
  const { data: accounts } = useQuery({ queryKey: ["positions"], queryFn: () => api.positions() });

  return (
    <div className="grid gap-3 sm:grid-cols-2">
      {accounts?.map((a) => (
        <section key={a.account} className="rounded-xl border border-line bg-raised p-4">
          <div className="mb-1 flex items-center gap-2">
            <Badge tone={a.accountKind === "EOA" ? "accent" : "warn"}>
              {a.accountKind === "EOA" ? "EOA" : "Smart account"}
            </Badge>
            <span className="tnum text-xs text-ink-3">{shortAddress(a.account)}</span>
          </div>
          <div className="tnum mt-2 text-2xl font-semibold text-ink">{formatUsd(a.collateral)}</div>
          <div className="tnum mt-0.5 text-xs text-ink-3">
            {formatUsd(a.reservedCollateral)} reserved by open orders
          </div>
        </section>
      ))}
      {wallet && (
        <section className="rounded-xl border border-line bg-raised p-4">
          <div className="mb-1 flex items-center gap-2">
            <Badge tone={wallet.sponsorshipAvailable ? "yes" : "no"}>
              {wallet.sponsorshipAvailable ? "Gas sponsorship on" : "Sponsorship off"}
            </Badge>
          </div>
          <div className="mt-2 text-sm text-ink">
            Smart account {wallet.deployed ? "deployed" : "not yet deployed"}
          </div>
          <div className="tnum mt-0.5 text-xs text-ink-3">{shortAddress(wallet.account)}</div>
          <p className="mt-2 text-xs leading-relaxed text-ink-3">
            Sponsored deployment and redemptions go through the relayer — you sign, the relayer pays gas. Direct
            on-chain execution at your own cost always remains available.
          </p>
        </section>
      )}
    </div>
  );
}

function PositionsTable() {
  const api = getApiClient();
  const queryClient = useQueryClient();
  const { data, isLoading } = useQuery({ queryKey: ["positions"], queryFn: () => api.positions() });

  // merge burns min(yes, no) pairs back into collateral; redeem pays winning
  // shares $1 each. both are direct wallet→CTF calls in the real system.
  const act = useMutation({
    mutationFn: async (action: { kind: "merge" | "redeem"; position: Position }) => {
      const p = action.position;
      // mock ops key off marketId alone; the chain implementation will read
      // the full market (token ids, condition) from the deployment config
      const market = { marketId: p.marketId, status: "CLOSED" } as Market;
      const ops = getPositionOps();
      if (action.kind === "merge") {
        const pairUnits = BigInt(p.yesShares) < BigInt(p.noShares) ? BigInt(p.yesShares) : BigInt(p.noShares);
        await ops.merge(market, pairUnits);
        return { merged: pairUnits, paid: undefined as bigint | undefined };
      }
      const paid = await ops.redeem(market);
      return { merged: undefined as bigint | undefined, paid };
    },
    onSuccess: (result, action) => {
      if (action.kind === "merge") {
        toast.success("Positions merged", { description: `${formatShares(result.merged!)} pairs back to ${formatUsd(result.merged!)} collateral` });
      } else {
        toast.success("Redeemed", { description: `${formatUsd(result.paid!)} paid out to your collateral balance` });
      }
      queryClient.invalidateQueries({ queryKey: ["positions"] });
    },
    onError: (e) => toast.error("Operation failed", { description: e instanceof Error ? e.message : "unknown error" }),
  });

  if (isLoading) return <Skeleton className="h-48" />;
  const positions = data?.flatMap((a) => a.positions) ?? [];
  if (positions.length === 0) return <EmptyTable copy="No positions yet — confirmed fills settle into positions here." />;

  return (
    <section className="overflow-hidden rounded-xl border border-line bg-raised">
      <table className="w-full text-[13px]">
        <thead>
          <tr className="border-b border-line text-left text-[11px] text-ink-3">
            <th className="px-4 py-2 font-medium">Market</th>
            <th className="py-2 font-medium">Outcome</th>
            <th className="py-2 text-right font-medium">Yes shares</th>
            <th className="py-2 text-right font-medium">No shares</th>
            <th className="py-2 text-right font-medium">Mark</th>
            <th className="px-4 py-2 text-right font-medium">Actions</th>
          </tr>
        </thead>
        <tbody>
          {positions.map((p) => {
            const mergeable = BigInt(p.yesShares) > 0n && BigInt(p.noShares) > 0n;
            return (
              <tr key={p.marketId} className="border-b border-line/60 last:border-0">
                <td className="max-w-72 px-4 py-2.5">
                  <Link href={`/events/${p.eventId}`} className="line-clamp-1 text-ink hover:text-accent-hover">
                    {p.eventTitle}
                  </Link>
                </td>
                <td className="py-2.5 text-ink-2">{p.outcomeLabel}</td>
                <td className="tnum py-2.5 text-right text-yes">{formatShares(p.yesShares)}</td>
                <td className="tnum py-2.5 text-right text-no">{formatShares(p.noShares)}</td>
                <td className="tnum py-2.5 text-right text-ink-2">
                  {p.yesPriceTick !== undefined ? formatProb(p.yesPriceTick) : "—"}
                </td>
                <td className="px-4 py-2.5">
                  <div className="flex items-center justify-end gap-1.5">
                    {mergeable && (
                      <Button size="sm" variant="ghost" disabled={act.isPending} onClick={() => act.mutate({ kind: "merge", position: p })}>
                        Merge
                      </Button>
                    )}
                    {p.redeemable && (
                      <Button size="sm" variant="yes" disabled={act.isPending} onClick={() => act.mutate({ kind: "redeem", position: p })}>
                        {act.isPending ? <Spinner /> : null}
                        Redeem
                      </Button>
                    )}
                    {!mergeable && !p.redeemable && <span className="text-xs text-ink-3">—</span>}
                  </div>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </section>
  );
}

function OrdersTable() {
  const api = getApiClient();
  const { data, isLoading } = useQuery({
    queryKey: ["orders"],
    queryFn: () => api.listOrders(),
    refetchInterval: 4000,
  });
  if (isLoading) return <Skeleton className="h-48" />;
  if (!data?.length) return <EmptyTable copy="No orders yet." />;

  return (
    <section className="overflow-hidden rounded-xl border border-line bg-raised">
      <table className="w-full text-[13px]">
        <thead>
          <tr className="border-b border-line text-left text-[11px] text-ink-3">
            <th className="px-4 py-2 font-medium">Order</th>
            <th className="py-2 font-medium">Side</th>
            <th className="py-2 text-right font-medium">Price</th>
            <th className="py-2 text-right font-medium">Total</th>
            <th className="py-2 text-right font-medium">Resting</th>
            <th className="py-2 text-right font-medium">Settling</th>
            <th className="py-2 text-right font-medium">Confirmed</th>
            <th className="px-4 py-2 text-right font-medium">State</th>
          </tr>
        </thead>
        <tbody>
          {data.map((o) => (
            <tr key={o.orderHash} className="border-b border-line/60 last:border-0">
              <td className="tnum px-4 py-2.5 text-ink-3" title={o.orderHash}>{shortHash(o.orderHash, 5)}</td>
              <td className="py-2.5">
                <span className={`text-[12px] font-medium ${o.side === SIDE_BUY ? "text-yes" : "text-no"}`}>
                  {o.side === SIDE_BUY ? "Buy" : "Sell"} {o.outcomeLabel}
                </span>
              </td>
              <td className="tnum py-2.5 text-right text-ink">{formatTick(o.yesPriceTick)}</td>
              <td className="tnum py-2.5 text-right text-ink-2">{formatShares(o.totalShares)}</td>
              <td className="tnum py-2.5 text-right text-ink">{formatShares(o.unmatchedShares)}</td>
              <td className="tnum py-2.5 text-right text-warn">{formatShares(o.pendingShares)}</td>
              <td className="tnum py-2.5 text-right text-ink-2">{formatShares(o.confirmedShares)}</td>
              <td className="px-4 py-2.5 text-right">
                <Badge tone={o.openState === "OPEN" ? "yes" : "neutral"}>{o.openState.toLowerCase()}</Badge>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}

const FILL_TONE: Record<Fill["status"], "yes" | "warn" | "no" | "accent" | "neutral"> = {
  MATCHED: "accent",
  SUBMITTED: "accent",
  MINED: "warn",
  CONFIRMED: "yes",
  FAILED: "no",
};

function FillsTable() {
  const api = getApiClient();
  const { data, isLoading } = useQuery({
    queryKey: ["fills"],
    queryFn: () => api.listFills(),
    refetchInterval: 4000,
  });
  if (isLoading) return <Skeleton className="h-48" />;
  if (!data?.length) return <EmptyTable copy="No fills yet — matched orders progress through on-chain settlement here." />;

  return (
    <section className="overflow-hidden rounded-xl border border-line bg-raised">
      <table className="w-full text-[13px]">
        <thead>
          <tr className="border-b border-line text-left text-[11px] text-ink-3">
            <th className="px-4 py-2 font-medium">Fill</th>
            <th className="py-2 font-medium">Side</th>
            <th className="py-2 font-medium">Role</th>
            <th className="py-2 text-right font-medium">Price</th>
            <th className="py-2 text-right font-medium">Shares</th>
            <th className="py-2 text-right font-medium">Fee</th>
            <th className="py-2 text-right font-medium">Tx</th>
            <th className="px-4 py-2 text-right font-medium">Status</th>
          </tr>
        </thead>
        <tbody>
          {data.map((f) => (
            <tr key={f.fillId} className="border-b border-line/60 last:border-0">
              <td className="tnum px-4 py-2.5 text-ink-3" title={f.fillId}>{shortHash(f.fillId, 5)}</td>
              <td className="py-2.5">
                <span className={`text-[12px] font-medium ${f.side === SIDE_BUY ? "text-yes" : "text-no"}`}>
                  {f.side === SIDE_BUY ? "Buy" : "Sell"} {f.outcomeLabel}
                </span>
              </td>
              <td className="py-2.5 text-xs text-ink-3">{f.role.toLowerCase()}</td>
              <td className="tnum py-2.5 text-right text-ink">{formatTick(f.yesPriceTick)}</td>
              <td className="tnum py-2.5 text-right text-ink">{formatShares(f.shares)}</td>
              <td className="tnum py-2.5 text-right text-ink-2">{formatUsd(f.feeAmount)}</td>
              <td className="tnum py-2.5 text-right text-ink-3">{f.txHash ? shortHash(f.txHash, 4) : "—"}</td>
              <td className="px-4 py-2.5 text-right">
                <Badge tone={FILL_TONE[f.status]}>
                  {f.status !== "CONFIRMED" && f.status !== "FAILED" && <Spinner className="h-2.5 w-2.5" />}
                  {f.status.toLowerCase()}
                </Badge>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}

function EmptyTable({ copy }: { copy: string }) {
  return (
    <div className="rounded-xl border border-line bg-raised px-4 py-12 text-center text-xs text-ink-3">{copy}</div>
  );
}
