"use client";

import { useEffect, useRef, useState } from "react";
import { ChevronDown, Copy, FlaskConical, LogOut, Wallet } from "lucide-react";
import { TEST_ACCOUNTS, useWallet } from "@/lib/wallet";
import { shortAddress } from "@/lib/format";
import { Button, Spinner } from "./ui";

/**
 * Connect + SIWE sign-in in one flow. On the disposable local chain, well-known
 * Anvil test accounts are first-class citizens — a browser wallet is optional.
 * Popovers scale from their trigger, never center.
 */
export function ConnectButton() {
  const { status, address, error, testAccountLabel, connect, connectTestAccount, disconnect } = useWallet();
  const [open, setOpen] = useState<"account" | "test" | null>(null);
  const [copied, setCopied] = useState(false);
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const onDown = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) setOpen(null);
    };
    document.addEventListener("mousedown", onDown);
    return () => document.removeEventListener("mousedown", onDown);
  }, [open]);

  const busy = status === "connecting" || status === "signing-in";
  const hasInjected = status !== "no-injected";

  if (status !== "signed-in" || !address) {
    return (
      <div ref={ref} className="relative flex items-center gap-2">
        {error && !open && (
          <span role="alert" className="absolute top-full right-0 z-50 mt-2 w-56 rounded-md border border-no/30 bg-overlay p-2 text-xs text-no">
            {error}
          </span>
        )}
        {hasInjected && (
          <Button size="sm" onClick={connect} disabled={busy}>
            {busy ? <Spinner /> : <Wallet size={14} />}
            {status === "signing-in" ? "Sign in…" : status === "connecting" ? "Connecting…" : "Connect wallet"}
          </Button>
        )}
        <button
          onClick={() => setOpen(open === "test" ? null : "test")}
          disabled={busy}
          aria-expanded={open === "test"}
          className={`pressable flex h-8 items-center gap-1.5 rounded-md border px-3 text-[13px] font-medium ${
            hasInjected
              ? "border-line bg-transparent text-ink-2 hover:bg-hover hover:text-ink"
              : "border-accent/40 bg-accent text-white hover:bg-accent-hover"
          }`}
        >
          {busy && !hasInjected ? <Spinner /> : <FlaskConical size={13} />}
          <span className={hasInjected ? "sr-only sm:not-sr-only" : undefined}>Test account</span>
          <ChevronDown size={12} className={`transition-transform duration-150 ${open === "test" ? "rotate-180" : ""}`} />
        </button>
        {open === "test" && (
          <div
            className="absolute top-full right-0 z-50 mt-2 w-60 origin-top-right rounded-xl border border-line bg-overlay p-1.5 shadow-2xl shadow-black/50"
            style={{ animation: "rise 160ms var(--ease-out-strong)" }}
          >
            <div className="px-2.5 pt-1.5 pb-2 text-[11px] leading-snug text-ink-3">
              Local Anvil keys — disposable chain, no real funds
            </div>
            {TEST_ACCOUNTS.map((a, i) => (
              <button
                key={a.address}
                onClick={() => {
                  setOpen(null);
                  connectTestAccount(i);
                }}
                className="pressable hoverable flex w-full items-center justify-between rounded-lg px-2.5 py-2 text-left"
              >
                <span className="text-[13px] font-medium text-ink">{a.label}</span>
                <span className="tnum text-xs text-ink-3">{shortAddress(a.address)}</span>
              </button>
            ))}
          </div>
        )}
      </div>
    );
  }

  return (
    <div ref={ref} className="relative">
      <button
        onClick={() => setOpen(open === "account" ? null : "account")}
        className="pressable hoverable flex h-8 items-center gap-2 rounded-full border border-line bg-overlay px-3 text-[13px]"
      >
        <span className="h-1.5 w-1.5 rounded-full bg-yes" />
        {testAccountLabel && (
          <span className="flex items-center gap-1 text-[11px] font-medium text-warn">
            <FlaskConical size={11} />
            {testAccountLabel}
          </span>
        )}
        <span className="tnum">{shortAddress(address)}</span>
      </button>
      {open === "account" && (
        <div
          className="absolute right-0 z-50 mt-2 w-64 origin-top-right rounded-xl border border-line bg-overlay p-3 shadow-2xl shadow-black/50"
          style={{ animation: "rise 160ms var(--ease-out-strong)" }}
        >
          <div className="mb-2 text-[11px] font-medium tracking-wide text-ink-3 uppercase">Session wallet</div>
          <div className="mb-3 flex items-center justify-between gap-2">
            <span className="tnum text-sm text-ink">{shortAddress(address)}</span>
            <button
              className="pressable hoverable rounded-md p-1.5 text-ink-2"
              onClick={() => {
                navigator.clipboard.writeText(address);
                setCopied(true);
                setTimeout(() => setCopied(false), 1200);
              }}
              title="Copy address"
            >
              <Copy size={13} className={copied ? "text-yes" : undefined} />
            </button>
          </div>
          <Button
            variant="outline"
            size="sm"
            className="w-full"
            onClick={() => {
              setOpen(null);
              disconnect();
            }}
          >
            <LogOut size={13} />
            Disconnect
          </Button>
        </div>
      )}
    </div>
  );
}
