"use client";

import { useEffect, useRef, useState } from "react";
import { ChevronDown, Copy, FlaskConical, LogOut, Wallet } from "lucide-react";
import { TEST_ACCOUNTS, testAccountsEnabled, useWallet } from "@/lib/wallet";
import { isMockMode } from "@/lib/client";
import { shortAddress } from "@/lib/format";
import { Button, Spinner } from "./ui";

/**
 * Connect + SIWE sign-in in one flow. On the disposable local chain, well-known
 * Anvil test accounts are first-class citizens — a browser wallet is optional.
 * Popovers scale from their trigger, never center.
 */
export function ConnectButton() {
  const { status, address, error, canSign, testAccountLabel, connect, connectTestAccount, disconnect,
    sponsored, walletInfo, setFundingMode } = useWallet();
  const [open, setOpen] = useState<"account" | "connect" | null>(null);
  const [copied, setCopied] = useState<"owner" | "trading" | null>(null);
  const copy = async (value: string, kind: "owner" | "trading") => {
    await navigator.clipboard.writeText(value);
    setCopied(kind);
    setTimeout(() => setCopied(null), 1200);
  };
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const onDown = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) setOpen(null);
    };
    const onKey = (e: KeyboardEvent) => { if (e.key === "Escape") setOpen(null); };
    document.addEventListener("mousedown", onDown);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("mousedown", onDown);
      document.removeEventListener("keydown", onKey);
    };
  }, [open]);

  const busy = status === "connecting" || status === "signing-in" || status === "restoring";

  if (status !== "signed-in" || !address) {
    return (
      <div ref={ref} className="relative flex items-center gap-2">
        {error && !open && (
          <span role="alert" className="absolute top-full right-0 z-50 mt-2 w-56 rounded-md border border-no/30 bg-overlay p-2 text-xs text-no">
            {error}
          </span>
        )}
        <Button size="sm" className="min-h-10" disabled={busy} aria-expanded={testAccountsEnabled ? open === "connect" : undefined}
          onClick={() => testAccountsEnabled ? setOpen(open === "connect" ? null : "connect") : void connect()}>
          {busy ? <Spinner /> : <Wallet size={14} />}
          {busy ? "Connecting..." : "Connect wallet"}
          {testAccountsEnabled && <ChevronDown size={12} aria-hidden />}
        </Button>
        {open === "connect" && (
          <div
            className="absolute top-full right-0 z-50 mt-2 w-60 origin-top-right rounded-xl border border-line bg-overlay p-1.5 shadow-2xl shadow-black/50"
            style={{ animation: "rise 160ms var(--ease-out-strong)" }}
          >
            <button type="button" className="pressable hoverable flex min-h-10 w-full items-center gap-2 rounded-lg px-2.5 text-left text-sm text-ink"
              onClick={() => { setOpen(null); void connect(); }}>
              <Wallet size={14} aria-hidden /> Browser wallet
            </button>
            <div className="mt-1 border-t border-line px-2.5 pt-2 pb-1 text-[11px] text-ink-2">Local test wallets</div>
            {TEST_ACCOUNTS.map((a, i) => (
              <button
                key={a.address}
                onClick={() => {
                  setOpen(null);
                  connectTestAccount(i);
                }}
                className="pressable hoverable flex min-h-10 w-full items-center justify-between rounded-lg px-2.5 text-left"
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
        aria-expanded={open === "account"}
        className="pressable hoverable flex h-10 items-center gap-2 rounded-full border border-line bg-overlay px-3 text-[13px]"
      >
        <span className="h-1.5 w-1.5 rounded-full bg-yes" />
        {testAccountLabel && (
          <span className="flex items-center gap-1 text-[11px] font-medium text-warn">
            <FlaskConical size={11} />
            {testAccountLabel}
          </span>
        )}
        <span className={testAccountLabel ? "tnum hidden sm:inline" : "tnum"}>{shortAddress(address)}</span>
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
              onClick={() => void copy(address, "owner")}
              title="Copy address"
            >
              <Copy size={13} className={copied === "owner" ? "text-yes" : undefined} />
            </button>
          </div>
          {!canSign && <p className="mb-2 text-xs text-ink-2">Read-only session. Reconnect your wallet to sign orders.</p>}
          {!isMockMode() && (
            <div className="mb-3 space-y-2 border-y border-line py-3">
              <fieldset>
                <legend className="mb-2 text-xs font-medium text-ink-2">Execution mode</legend>
                <div className="grid grid-cols-2 gap-1.5">
                  <Button size="sm" variant={sponsored ? "primary" : "outline"} aria-pressed={sponsored}
                    onClick={() => setFundingMode("sponsored")}>Sponsored</Button>
                  <Button size="sm" variant={sponsored ? "outline" : "primary"} aria-pressed={!sponsored}
                    onClick={() => setFundingMode("direct")}>Direct</Button>
                </div>
              </fieldset>
              <p className="text-xs text-ink-2">
                {sponsored ? "The relayer pays gas. Trading uses a separate account you control." : "Direct contract transactions spend ETH from your connected wallet."}
              </p>
              {sponsored && walletInfo && (
                <button type="button" title={walletInfo.account} aria-label="Copy trading wallet address"
                  className="hoverable flex min-h-9 w-full items-center justify-between gap-2 rounded-md px-2 text-xs text-ink-2"
                  onClick={() => void copy(walletInfo.account, "trading")}>
                  <span>Trading wallet <span className="tnum">{shortAddress(walletInfo.account)}</span></span>
                  <Copy size={13} className={copied === "trading" ? "text-yes" : undefined} />
                </button>
              )}
            </div>
          )}
          <Button
            variant="outline"
            size="sm"
            className="w-full"
            onClick={() => {
              void disconnect().then((signedOut) => {
                if (signedOut) setOpen(null);
              });
            }}
          >
            <LogOut size={13} />
            Disconnect
          </Button>
          {error && <p role="alert" className="mt-2 text-xs text-no">{error}</p>}
        </div>
      )}
    </div>
  );
}
