/** Display formatting — consistent, compact, tabular-numeral friendly. */

/** Minor-unit decimal string → human amount with up to `maxDecimals` decimals, never fewer than `minDecimals`. */
export function formatAmount(minorUnits: string | bigint, maxDecimals = 2, minDecimals = 0): string {
  const units = typeof minorUnits === "string" ? BigInt(minorUnits || "0") : minorUnits;
  const negative = units < 0n;
  const abs = negative ? -units : units;
  const whole = abs / 1_000_000n;
  const frac = abs % 1_000_000n;
  let out = whole.toLocaleString("en-US");
  if (maxDecimals > 0) {
    let fracStr = frac.toString().padStart(6, "0").slice(0, maxDecimals);
    fracStr = fracStr.replace(/0+$/, "");
    while (fracStr.length < minDecimals) fracStr += "0";
    if (fracStr) out += "." + fracStr;
  }
  return (negative ? "-" : "") + out;
}

/** Shares are in the same 6-decimal minor units as collateral. */
export function formatShares(minorUnits: string | bigint): string {
  return formatAmount(minorUnits, 2);
}

/** A YES tick (1..99) displayed as a price in cents. */
export function formatTick(tick: number): string {
  return `${tick}¢`;
}

/** A YES tick as an implied probability. */
export function formatProb(tick: number): string {
  return `${tick}%`;
}

export function formatUsd(minorUnits: string | bigint): string {
  return `$${formatAmount(minorUnits, 4, 2)}`;
}

export function shortHash(hash: string, chars = 6): string {
  if (hash.length <= chars * 2 + 2) return hash;
  return `${hash.slice(0, chars + 2)}…${hash.slice(-chars)}`;
}

export function shortAddress(addr: string): string {
  if (!addr.startsWith("0x") || addr.length < 12) return addr;
  return `${addr.slice(0, 6)}…${addr.slice(-4)}`;
}

export function formatTime(iso: string): string {
  const d = new Date(iso);
  return d.toLocaleDateString("en-US", { month: "short", day: "numeric" }) +
    " " + d.toLocaleTimeString("en-US", { hour: "2-digit", minute: "2-digit", hour12: false });
}

/** "in 3d 4h" / "ended 2d ago" style relative close time. */
export function relativeClose(iso: string, now = Date.now()): string {
  const ms = new Date(iso).getTime() - now;
  const abs = Math.abs(ms);
  const days = Math.floor(abs / 86_400_000);
  const hours = Math.floor((abs % 86_400_000) / 3_600_000);
  const mins = Math.floor((abs % 3_600_000) / 60_000);
  const parts =
    days > 0 ? `${days}d ${hours}h` : hours > 0 ? `${hours}h ${mins}m` : `${Math.max(mins, 1)}m`;
  return ms >= 0 ? `closes in ${parts}` : `closed ${parts} ago`;
}
