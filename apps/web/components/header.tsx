"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { isMockMode } from "@/lib/client";
import { ConnectButton } from "./connect-button";
import { WalletFunds } from "./wallet-funds";

const destinations = [
  { href: "/", label: "Markets" },
  { href: "/portfolio", label: "Portfolio" },
];

export function Header() {
  const pathname = usePathname();
  return (
    <header className="sticky top-0 z-40 border-b border-line bg-base/95 backdrop-blur-md">
      <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-x-3 px-4 sm:px-6 md:gap-x-7">
        <Link href="/" className="pressable flex h-14 items-center gap-2.5">
          <Logo />
          <span className="text-[15px] font-semibold tracking-tight text-ink">PredictMarket</span>
        </Link>
        <nav aria-label="Main navigation" className="order-last flex basis-full items-center gap-1 md:order-none md:mr-auto md:basis-auto">
          {destinations.map(({ href, label }) => {
            const active = pathname === href || (href === "/" && pathname.startsWith("/events/"));
            return (
              <Link
                key={href}
                href={href}
                aria-current={active ? (pathname === href ? "page" : "location") : undefined}
                className={`flex min-h-11 items-center border-b-2 px-3 text-[13px] font-medium transition-colors md:min-h-14 ${
                  active ? "border-accent text-ink" : "border-transparent text-ink-2 hover:text-ink"
                }`}
              >
                {label}
              </Link>
            );
          })}
        </nav>
        <div className="ml-auto flex min-h-12 items-center gap-2 sm:gap-3">
          {isMockMode() && (
            <span className="tnum hidden text-[10px] tracking-wider text-warn uppercase lg:inline">Demo mode</span>
          )}
          <WalletFunds />
          <ConnectButton />
        </div>
      </div>
    </header>
  );
}

/** Geometric mark: a probability curve rising through a square frame. */
function Logo() {
  return (
    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" aria-hidden>
      <rect x="1.5" y="1.5" width="21" height="21" rx="5.5" stroke="var(--color-accent)" strokeWidth="2" />
      <path
        d="M5 16.5c3.5 0 4.5-7 7.5-7s4 4.5 6.5 4.5"
        stroke="var(--color-yes)"
        strokeWidth="2"
        strokeLinecap="round"
      />
    </svg>
  );
}
