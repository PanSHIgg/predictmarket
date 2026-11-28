import type { Market, Order } from "./types";
import { SIDE_BUY, SIDE_SELL, type Side } from "./types";
import { shareUnits } from "./fees";

/**
 * EIP-712 order construction per spec/fixtures/binary-mint.json.
 *
 * Amount semantics (pre-fee limit, 6-decimal minor units):
 *  - BUY  token @ tick t, s shares: makerAmount = s·t/100 collateral offered, takerAmount = s shares wanted
 *  - SELL token @ tick t, s shares: makerAmount = s shares offered,          takerAmount = s·t/100 collateral wanted
 * Price is always expressed in the traded token's own cents; NO trades use the
 * NO token id with its own tick (= 100 − yesTick in YES-normalized coordinates).
 */

export function randomSalt(): string {
  const bytes = new Uint8Array(32);
  crypto.getRandomValues(bytes);
  // clear the top bit — keeps the value comfortably inside uint256 and positive in every bignum impl
  bytes[0] &= 0x7f;
  return BigInt("0x" + Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("")).toString();
}

export interface OrderParams {
  market: Market;
  outcome: "YES" | "NO";
  side: Side;
  /** Shares in human units (e.g. 10.5); quantized to the market size step. */
  shares: number;
  /** Limit price of the traded token in integer cents 1..99. */
  tokenTick: number;
  maker: string;
}

export function buildOrder(params: OrderParams): Order {
  const { market, outcome, side, shares, tokenTick, maker } = params;
  if (tokenTick < 1 || tokenTick > 99) throw new Error("tick out of range");
  const tokenId = outcome === "YES" ? market.yesTokenId : market.noTokenId;
  const sUnits = shareUnits(shares);
  const quote = (sUnits * BigInt(tokenTick)) / 100n;
  if (quote * 100n !== sUnits * BigInt(tokenTick)) throw new Error("quote not exactly divisible");
  const deadline = Math.floor(new Date(market.closesAt).getTime() / 1000);

  const buying = side === SIDE_BUY;
  return {
    salt: randomSalt(),
    maker,
    tokenId,
    side,
    makerAmount: buying ? quote.toString() : sUnits.toString(),
    takerAmount: buying ? sUnits.toString() : quote.toString(),
    deadline: deadline.toString(),
    maxFeeRateBps: market.feeRateBps,
  };
}

export { SIDE_BUY, SIDE_SELL };
