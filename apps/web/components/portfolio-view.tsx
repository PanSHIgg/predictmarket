"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowUpRight } from "lucide-react";
import Link from "next/link";
import { useState } from "react";
import { toast } from "sonner";
import { getApiClient, isMockMode } from "@/lib/client";
import { formatProb, formatShares, formatTick, formatUsd, shortAddress, shortHash } from "@/lib/format";
import { eventHref } from "@/lib/market-entry";
import { mergeablePairs } from "@/lib/position-ops";
import { SIDE_BUY, type Fill } from "@/lib/types";
import { useWallet } from "@/lib/wallet";
import { Badge, Button, SegmentedControl, Skeleton, Spinner } from "./ui";

type Tab = "positions" | "orders" | "fills";

/**
 * Portfolio: confirmed on-chain positions, open orders, and fill history,
 * plus the funding-account panel. EOA and smart-account balances are never
 * merged — they are separate funding sources by design.
 */
export function PortfolioView() {
  const { status } = useWallet();
  const signedIn = status === "signed-in";
  const [tab, setTab] = useState<Tab>("positions");

  if (!signedIn) {
    return (
      <div className="mx-auto mt-12 max-w-sm text-center sm:mt-24">
        <h1 className="mb-2 text-3xl font-semibold tracking-tight text-ink">Portfolio</h1>
        <p className="mb-4 text-sm text-ink-2">Sign in from the header to manage your shares, open orders and payouts.</p>
        <Link href="/" className="text-sm font-medium text-accent-hover hover:text-ink">Browse markets</Link>
      </div>
    );
  }

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="text-3xl font-semibold tracking-tight text-ink sm:text-4xl">Portfolio</h1>
          <p className="mt-2 text-sm text-ink-2">Shares, payouts and trading activity by account.</p>
        </div>
        <SegmentedControl<Tab>
          className="w-full sm:w-72"
          label="Portfolio view"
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
  const { address } = useWallet();
  const refetchInterval = isMockMode() ? false : 15_000;
  const { data: wallet } = useQuery({ queryKey: ["wallet-info", address], queryFn: () => api.walletInfo(), refetchInterval });
  const { data: accounts } = useQuery({ queryKey: ["positions", address], queryFn: () => api.positions(), refetchInterval });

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
            Relayer availability is reported by the API. This panel does not submit wallet transactions.
          </p>
        </section>
      )}
    </div>
  );
}

function PositionsTable() {
  const api = getApiClient();
  const { address } = useWallet();
  const { data, isLoading, isError, refetch } = useQuery({ queryKey: ["positions", address], queryFn: () => api.positions(), refetchInterval: isMockMode() ? false : 15_000 });

  if (isLoading) return <Skeleton className="h-48" />;
  if (isError) {
    return (
      <div role="alert" className="rounded-xl border border-line bg-raised p-5">
        <p className="text-sm text-ink-2">Positions could not load.</p>
        <Button className="mt-3" variant="outline" size="sm" onClick={() => refetch()}>Retry</Button>
      </div>
    );
  }
  const accounts = data?.filter((a) => a.positions.length > 0) ?? [];
  if (accounts.length === 0) {
    return (
      <section className="rounded-xl border border-line bg-raised px-5 py-8">
        <h2 className="font-semibold text-ink">No shares to manage</h2>
        <p className="mt-1 text-sm text-ink-2">Confirmed trades and splits appear here.</p>
        <Link href="/" className="mt-3 inline-flex text-sm font-medium text-accent-hover hover:text-ink">Browse markets</Link>
      </section>
    );
  }

  return (
    <div className="space-y-4">
      {accounts.map((account) => (
        <section key={account.account} className="rounded-xl border border-line bg-raised">
          <h2 className="flex flex-wrap items-baseline gap-2 border-b border-line px-4 py-3 text-sm font-medium text-ink">
            {account.accountKind === "EOA" ? "Wallet positions" : "Smart account positions"}
            <span className="tnum text-xs font-normal text-ink-2">{shortAddress(account.account)}</span>
          </h2>
          <ul className="divide-y divide-line">
            {account.positions.map((position) => {
              const pairs = mergeablePairs(position);
              return (
                <li key={position.marketId} className="grid gap-3 px-4 py-4 md:grid-cols-[minmax(0,1fr)_auto_8rem] md:items-center md:gap-5">
                  <div className="min-w-0">
                    <p className="text-sm font-medium wrap-anywhere text-ink">{position.eventTitle}</p>
                    <div className="mt-1 flex flex-wrap items-center gap-2 text-xs text-ink-2">
                      <span className="wrap-anywhere">{position.outcomeLabel}</span>
                      {position.redeemable ? <Badge tone="yes">Payout available</Badge> : pairs > 0n && <Badge>{formatShares(pairs)} pairs available</Badge>}
                    </div>
                  </div>
                  <dl className="flex flex-wrap gap-x-6 gap-y-1 text-xs">
                    <div><dt className="text-ink-2">Yes shares</dt><dd className="tnum text-yes">{formatShares(position.yesShares)}</dd></div>
                    <div><dt className="text-ink-2">No shares</dt><dd className="tnum text-no">{formatShares(position.noShares)}</dd></div>
                    {position.yesPriceTick !== undefined && (
                      <div><dt className="text-ink-2">Yes mark</dt><dd className="tnum text-ink">{formatProb(position.yesPriceTick)}</dd></div>
                    )}
                  </dl>
                  <Link href={eventHref(position.eventId, "positions", position.marketId)} className={`pressable inline-flex min-h-10 w-fit items-center gap-1.5 rounded-md border px-3 text-[13px] font-medium whitespace-nowrap ${
                    position.redeemable ? "border-yes/30 bg-yes/10 text-yes hover:bg-yes/20" : "border-line-strong text-ink-2 hover:bg-hover hover:text-ink"
                  }`}>
                    {position.redeemable ? "View payout" : "Manage shares"} <ArrowUpRight size={13} aria-hidden />
                  </Link>
                </li>
              );
            })}
          </ul>
        </section>
      ))}
    </div>
  );
}

function OrdersTable() {
  const api = getApiClient();
  const { address } = useWallet();
  const { data, isLoading, isError } = useQuery({
    queryKey: ["orders", address],
    queryFn: () => api.listOrders(),
    refetchInterval: 30_000,
  });
  if (isLoading) return <Skeleton className="h-48" />;
  if (isError) return <EmptyTable copy="Orders could not load." />;
  if (!data?.length) return <EmptyTable copy="No orders yet." />;

  return (
    <section className="overflow-x-auto rounded-xl border border-line bg-raised">
      <table className="w-full text-[13px]">
        <thead>
          <tr className="border-b border-line text-left text-[11px] text-ink-3">
            <th className="px-4 py-2 font-medium">Order</th>
            <th className="py-2 font-medium">Side</th>
            <th className="py-2 text-right font-medium">YES price</th>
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
  const { address } = useWallet();
  const { data, isLoading, isError } = useQuery({
    queryKey: ["fills", address],
    queryFn: () => api.listFills(),
    refetchInterval: 30_000,
  });
  if (isLoading) return <Skeleton className="h-48" />;
  if (isError) return <EmptyTable copy="Fills could not load." />;
  if (!data?.length) return <EmptyTable copy="No fills yet — matched orders progress through on-chain settlement here." />;

  return (
    <section className="overflow-x-auto rounded-xl border border-line bg-raised">
      <table className="w-full text-[13px]">
        <thead>
          <tr className="border-b border-line text-left text-[11px] text-ink-3">
            <th className="px-4 py-2 font-medium">Fill</th>
            <th className="py-2 font-medium">Side</th>
            <th className="py-2 font-medium">Role</th>
            <th className="py-2 text-right font-medium">YES price</th>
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
