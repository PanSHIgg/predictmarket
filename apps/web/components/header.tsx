import Link from "next/link";
import { ConnectButton } from "./connect-button";

export function Header() {
  return (
    <header className="sticky top-0 z-40 border-b border-line bg-base/80 backdrop-blur-md">
      <div className="mx-auto flex h-14 max-w-7xl items-center justify-between gap-6 px-4 sm:px-6">
        <div className="flex items-center gap-8">
          <Link href="/" className="pressable flex items-center gap-2.5">
            <Logo />
            <span className="text-[15px] font-semibold tracking-tight text-ink">PredictMarket</span>
          </Link>
          <nav className="hidden items-center gap-1 sm:flex">
            <NavLink href="/">Markets</NavLink>
            <NavLink href="/portfolio">Portfolio</NavLink>
          </nav>
        </div>
        <ConnectButton />
      </div>
    </header>
  );
}

function NavLink({ href, children }: { href: string; children: string }) {
  return (
    <Link
      href={href}
      className="pressable hoverable rounded-md px-3 py-1.5 text-[13.5px] font-medium text-ink-2 hover:text-ink"
    >
      {children}
    </Link>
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
