import type { Metadata } from "next";
import Link from "next/link";
import { ArrowLeft, ArrowUpRight } from "lucide-react";

export const metadata: Metadata = { title: "Market setup | PredictMarket" };

export default function MarketSetupPage() {
  return (
    <div className="mx-auto max-w-4xl py-2 sm:py-8">
      <Link href="/" className="inline-flex items-center gap-2 text-sm text-ink-2 hover:text-ink">
        <ArrowLeft size={15} aria-hidden /> Markets
      </Link>
      <header className="mt-6 border-b border-line pb-7">
        <p className="tnum mb-3 text-[11px] tracking-wider text-warn uppercase">Market admin</p>
        <h1 className="text-4xl font-semibold tracking-tight text-ink sm:text-5xl">Create a market</h1>
        <p className="mt-4 max-w-xl text-[15px] leading-relaxed text-ink-2">
          Market creation is an on-chain operation for the configured market admin.
          This page describes the setup; it does not submit a transaction.
        </p>
      </header>
      <ol className="divide-y divide-line">
        <li className="grid gap-3 py-6 sm:grid-cols-[12rem_1fr]">
          <h2 className="font-medium text-ink"><span className="tnum mr-3 text-accent-hover">01</span> Create the event</h2>
          <div className="space-y-2 text-sm leading-relaxed text-ink-2">
            <p><strong className="text-ink">Binary.</strong> Submit the question, rules and close time to <code className="break-all text-ink">BinaryMarketRegistry.createMarket</code>.</p>
            <p><strong className="text-ink">NegRisk.</strong> Use <code className="break-all text-ink">FixedEventRegistry.createEvent</code> to define all options together. The option set is fixed at creation.</p>
          </div>
        </li>
        <li className="grid gap-3 py-6 sm:grid-cols-[12rem_1fr]">
          <h2 className="font-medium text-ink"><span className="tnum mr-3 text-accent-hover">02</span> Register for trading</h2>
          <p className="text-sm leading-relaxed text-ink-2">
            Call <code className="text-ink">registerMarket</code> on the matching exchange with the question ID, fee rate and fee receiver.
            For NegRisk, register each child question separately.
          </p>
        </li>
        <li className="grid gap-3 border-b border-line py-6 sm:grid-cols-[12rem_1fr]">
          <h2 className="font-medium text-ink"><span className="tnum mr-3 text-accent-hover">03</span> Check the catalog</h2>
          <div className="space-y-3 text-sm leading-relaxed text-ink-2">
            <p>Once the indexer confirms the registration, the market becomes visible in Markets when the app uses the HTTP API.</p>
            <Link href="/" className="inline-flex items-center gap-1.5 font-medium text-accent-hover hover:text-ink">
              View markets <ArrowUpRight size={14} aria-hidden />
            </Link>
          </div>
        </li>
      </ol>
    </div>
  );
}
