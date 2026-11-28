/**
 * Fee and cost math in 6-decimal minor units, mirroring the on-chain contract.
 * All arithmetic uses bigint and floor division exactly like the EVM.
 *
 * Contract rule: fee = floor(shares * feeRateBps * tick * (100 - tick) / 100_000_000)
 * where `tick` is the price of the token the taker actually trades
 * (for NO trades that is 100 - yesTick).
 */

const SHARE_UNIT = 1_000_000n; // 1 share = 1e6 minor units, same decimals as MockUSD

export function shareUnits(shares: number): bigint {
  // shares arrive from user input; quantize to size-step precision (0.01 share)
  return BigInt(Math.round(shares * 100)) * (SHARE_UNIT / 100n);
}

export function unitsToShares(units: bigint): number {
  return Number(units) / Number(SHARE_UNIT);
}

/** Taker fee for trading `shareUnits_` at `tick` (the traded token's own price). */
export function takerFee(shareUnits_: bigint, feeRateBps: number, tick: number): bigint {
  if (feeRateBps === 0 || shareUnits_ === 0n) return 0n;
  const t = BigInt(tick);
  return (shareUnits_ * BigInt(feeRateBps) * t * (100n - t)) / 100_000_000n;
}

/** Upper bound a buyer must reserve on top of the limit quote: floor(shares * maxFeeRateBps / 40000). */
export function maxTakerFeeReserve(shareUnits_: bigint, maxFeeRateBps: number): bigint {
  return (shareUnits_ * BigInt(maxFeeRateBps)) / 40_000n;
}

/** Cost in collateral minor units for buying `shareUnits_` at `tick` — the pre-fee limit quote. */
export function buyQuote(shareUnits_: bigint, tick: number): bigint {
  return (shareUnits_ * BigInt(tick)) / 100n;
}

/** Proceeds in collateral minor units for selling `shareUnits_` at `tick`, before fees. */
export function sellProceeds(shareUnits_: bigint, tick: number): bigint {
  return (shareUnits_ * BigInt(tick)) / 100n;
}

/**
 * The tick of the token actually traded. YES trades at the YES tick;
 * NO trades at its own price, which is 100 - yesTick in YES-normalized book coordinates.
 */
export function tradedTokenTick(outcome: "YES" | "NO", yesTick: number): number {
  return outcome === "YES" ? yesTick : 100 - yesTick;
}

export interface CostBreakdown {
  /** Pre-fee quote the order limits to. */
  quote: bigint;
  /** Estimated taker fee at the current market fee rate, assuming immediate execution. */
  estimatedFee: bigint;
  /** Maximum fee reserve the backend will hold for a buy, at the order's maxFeeRateBps. */
  maxFeeReserve: bigint;
  /** Worst-case total debit for a buy (quote + maxFeeReserve), or best-case credit for a sell. */
  maxCost: bigint;
}

export function quoteBuy(shareUnits_: bigint, yesTick: number, outcome: "YES" | "NO", feeRateBps: number): CostBreakdown {
  const tick = tradedTokenTick(outcome, yesTick);
  const quote = buyQuote(shareUnits_, tick);
  const estimatedFee = takerFee(shareUnits_, feeRateBps, tick);
  const maxFeeReserve = maxTakerFeeReserve(shareUnits_, feeRateBps);
  return { quote, estimatedFee, maxFeeReserve, maxCost: quote + maxFeeReserve };
}

export function quoteSell(shareUnits_: bigint, yesTick: number, outcome: "YES" | "NO", feeRateBps: number): CostBreakdown {
  const tick = tradedTokenTick(outcome, yesTick);
  const quote = sellProceeds(shareUnits_, tick);
  const estimatedFee = takerFee(shareUnits_, feeRateBps, tick);
  const maxFeeReserve = 0n;
  return { quote, estimatedFee, maxFeeReserve, maxCost: quote - estimatedFee };
}
