import { decodeEventLog, encodeFunctionData, parseAbi, zeroHash, type Address } from "viem";
import { approveCollateral, approvePositions, bytes32, collateralAbi, contractAddress, ctfAbi } from "./chain-actions";
import type { Market, MarketEvent, Position } from "./types";
import type { SendCall } from "./wallet";
import { isMockMode } from "./client";
import {
  mockMerge,
  mockRedeem,
  mockSplit,
} from "./mock-api";

export interface PositionOps {
  split(market: Market, collateralUnits: bigint): Promise<void>;
  merge(market: Market, shareUnits: bigint): Promise<void>;
  redeem(market: Market, position: Position): Promise<bigint>;
}

const negRiskAbi = parseAbi([
  "function splitPosition(bytes32 conditionId, uint256 amount)",
  "function mergePositions(bytes32 conditionId, uint256 amount)",
  "function redeemPositions(bytes32 conditionId, uint256[] amounts)",
  "function convertPositions(bytes32 marketId, uint256 indexSet, uint256 amount)",
]);

const partition = [1n, 2n] as const;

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
};

export function getPositionOps(send: SendCall, owner: Address): PositionOps {
  if (isMockMode()) return mockOps;
  return {
    async split(market, amount) {
      const id = bytes32(market.conditionId);
      const collateral = contractAddress(market.tradeCollateral);
      if (market.kind === "NEGRISK") {
        const adapter = contractAddress(market.negRiskAdapter);
        await approveCollateral(send, owner, collateral, adapter, amount);
        await send(adapter, encodeFunctionData({ abi: negRiskAbi, functionName: "splitPosition", args: [id, amount] }));
      } else {
        const ctf = contractAddress(market.ctf);
        await approveCollateral(send, owner, collateral, ctf, amount);
        await send(ctf, encodeFunctionData({
          abi: ctfAbi, functionName: "splitPosition", args: [collateral, zeroHash, id, partition, amount],
        }));
      }
    },
    async merge(market, amount) {
      const ctf = contractAddress(market.ctf);
      const id = bytes32(market.conditionId);
      if (market.kind === "NEGRISK") {
        const adapter = contractAddress(market.negRiskAdapter);
        await approvePositions(send, owner, ctf, adapter);
        await send(adapter, encodeFunctionData({ abi: negRiskAbi, functionName: "mergePositions", args: [id, amount] }));
      } else {
        await send(ctf, encodeFunctionData({
          abi: ctfAbi, functionName: "mergePositions", args: [contractAddress(market.positionCollateral), zeroHash, id, partition, amount],
        }));
      }
    },
    async redeem(market, position) {
      const ctf = contractAddress(market.ctf);
      const id = bytes32(market.conditionId);
      const collateral = contractAddress(market.tradeCollateral);
      const negRisk = market.kind === "NEGRISK";
      const target = negRisk ? contractAddress(market.negRiskAdapter) : ctf;
      if (negRisk) await approvePositions(send, owner, ctf, target);
      const receipt = await send(target, negRisk
        ? encodeFunctionData({
          abi: negRiskAbi, functionName: "redeemPositions", args: [id, [BigInt(position.yesShares), BigInt(position.noShares)]],
        })
        : encodeFunctionData({
          abi: ctfAbi, functionName: "redeemPositions", args: [contractAddress(market.positionCollateral), zeroHash, id, partition],
        }));
      let payout = 0n;
      for (const log of receipt.logs) {
        if (log.address.toLowerCase() !== collateral.toLowerCase()) continue;
        try {
          const event = decodeEventLog({ abi: collateralAbi, eventName: "Transfer", topics: log.topics, data: log.data });
          if (event.args.to.toLowerCase() === owner.toLowerCase()) payout += event.args.value;
        } catch {
          // Other collateral events are not payout transfers.
        }
      }
      return payout;
    },
  };
}

export async function convertNoPositions(send: SendCall, owner: Address, market: Market, event: MarketEvent, indices: number[], amount: bigint) {
  if (market.kind !== "NEGRISK" || indices.length === 0 ||
      indices.some((index) => !event.markets.some((m) => m.outcomeIndex === index))) {
    throw new Error("Choose valid NegRisk options");
  }
  const adapter = contractAddress(market.negRiskAdapter);
  const indexSet = indices.reduce((bits, index) => bits | 1n << BigInt(index), 0n);
  await approvePositions(send, owner, contractAddress(market.ctf), adapter);
  await send(adapter, encodeFunctionData({
    abi: negRiskAbi, functionName: "convertPositions", args: [bytes32(event.adapterMarketId), indexSet, amount],
  }));
}
