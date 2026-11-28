import { BaseError, getAddress, parseAbi, encodeFunctionData, type Address, type Hex } from "viem";
import { chainClient } from "./chain";
import type { SendCall } from "./wallet";

export const collateralAbi = parseAbi([
  "function balanceOf(address owner) view returns (uint256)",
  "function allowance(address owner, address spender) view returns (uint256)",
  "function approve(address spender, uint256 amount) returns (bool)",
  "event Transfer(address indexed from, address indexed to, uint256 value)",
]);

export const ctfAbi = parseAbi([
  "function isApprovedForAll(address owner, address operator) view returns (bool)",
  "function setApprovalForAll(address operator, bool approved)",
  "function splitPosition(address collateral, bytes32 parent, bytes32 condition, uint256[] partition, uint256 amount)",
  "function mergePositions(address collateral, bytes32 parent, bytes32 condition, uint256[] partition, uint256 amount)",
  "function redeemPositions(address collateral, bytes32 parent, bytes32 condition, uint256[] indexSets)",
]);

export function contractAddress(value?: string): Address {
  if (!value) throw new Error("Contract configuration is missing. Restart the API with the deployment manifest.");
  return getAddress(value);
}

export function bytes32(value?: string): Hex {
  if (!value || !/^0x[\da-f]{64}$/i.test(value)) throw new Error("Invalid on-chain identifier");
  return value as Hex;
}

export function actionError(error: unknown) {
  if (error instanceof BaseError) return error.shortMessage;
  return error instanceof Error ? error.message : "Unknown transaction error";
}

export async function approveCollateral(send: SendCall, owner: Address, token: Address, spender: Address, amount: bigint) {
  const allowance = await chainClient.readContract({ address: token, abi: collateralAbi, functionName: "allowance", args: [owner, spender] });
  if (allowance < amount) {
    await send(token, encodeFunctionData({ abi: collateralAbi, functionName: "approve", args: [spender, amount] }));
  }
}

export async function approvePositions(send: SendCall, owner: Address, ctf: Address, operator: Address) {
  const approved = await chainClient.readContract({ address: ctf, abi: ctfAbi, functionName: "isApprovedForAll", args: [owner, operator] });
  if (!approved) {
    await send(ctf, encodeFunctionData({ abi: ctfAbi, functionName: "setApprovalForAll", args: [operator, true] }));
  }
}
