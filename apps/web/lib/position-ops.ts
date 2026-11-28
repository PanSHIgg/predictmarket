import type { Market, Position } from "./types";
import { isMockMode } from "./client";
import {
  mockDispute,
  mockMerge,
  mockPropose,
  mockRedeem,
  mockResolve,
  mockSplit,
} from "./mock-api";

/**
 * Position and resolution operations. These are direct wallet→contract calls
 * in the real system (CTF splitPosition/mergePositions/redeemPositions, UMA OO
 * propose/resolve) — the backend API is never in the loop. The mock implements
 * the same semantics in-browser so the whole lifecycle is demonstrable; the
 * chain implementation wires in once the deployment manifest is exported to
 * the frontend.
 */
export interface PositionOps {
  split(market: Market, collateralUnits: bigint): Promise<void>;
  merge(market: Market, shareUnits: bigint): Promise<void>;
  redeem(market: Market): Promise<bigint>;
  proposeResolution(market: Market, outcome: "YES" | "NO"): Promise<void>;
  disputeResolution(market: Market): Promise<void>;
  resolveMarket(market: Market): Promise<void>;
}

export function freeBalance(total: string, reserved: string): bigint {
  const free = BigInt(total) - BigInt(reserved);
  return free > 0n ? free : 0n;
}

export function mergeablePairs(position?: Position): bigint {
  if (!position) return 0n;
  const yes = freeBalance(position.yesShares, position.reservedYesShares);
  const no = freeBalance(position.noShares, position.reservedNoShares);
  return yes < no ? yes : no;
}

const latency = (ms = 160) => new Promise((r) => setTimeout(r, ms));

const mockOps: PositionOps = {
  async split(market, collateralUnits) {
    await latency();
    mockSplit(market, collateralUnits);
  },
  async merge(market, shareUnits) {
    await latency();
    mockMerge(market, shareUnits);
  },
  async redeem(market) {
    await latency(220);
    return mockRedeem(market);
  },
  async proposeResolution(market, outcome) {
    await latency();
    mockPropose(market, outcome);
  },
  async disputeResolution(market) {
    await latency();
    mockDispute(market);
  },
  async resolveMarket(market) {
    await latency();
    mockResolve(market);
  },
};

function notWired(): never {
  throw new Error(
    "on-chain position operations need the deployment manifest exported to the frontend — not wired yet; run in mock mode to exercise the lifecycle",
  );
}

/** Stub surface for the real chain implementation, wired in a later wave. */
const chainOps: PositionOps = {
  async split() {
    notWired();
  },
  async merge() {
    notWired();
  },
  async redeem() {
    notWired();
  },
  async proposeResolution() {
    notWired();
  },
  async disputeResolution() {
    notWired();
  },
  async resolveMarket() {
    notWired();
  },
};

export function getPositionOps(): PositionOps {
  return isMockMode() ? mockOps : chainOps;
}
