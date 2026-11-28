import { encodeFunctionData, encodePacked, keccak256, parseAbi, toHex, zeroAddress, type Address, type Hex } from "viem";
import { chain, chainClient } from "./chain";
import { approveCollateral, bytes32, contractAddress } from "./chain-actions";
import { getApiClient } from "./client";
import type { Market, MarketEvent } from "./types";
import type { SendCall } from "./wallet";

const adapterAbi = parseAbi([
  "struct Question { uint256 requestTimestamp; uint256 reward; uint256 proposalBond; uint256 liveness; uint256 emergencyResolutionTimestamp; bool resolved; bool paused; bool reset; bool refund; address rewardToken; address creator; bytes ancillaryData; }",
  "function getQuestion(bytes32 questionId) view returns (Question)",
  "function ready(bytes32 questionId) view returns (bool)",
  "function resolve(bytes32 questionId)",
]);

const oracleAbi = parseAbi([
  "struct Settings { bool eventBased; bool refundOnDispute; bool callbackOnPriceProposed; bool callbackOnPriceDisputed; bool callbackOnPriceSettled; uint256 bond; uint256 customLiveness; }",
  "struct Request { address proposer; address disputer; address currency; bool settled; Settings requestSettings; int256 proposedPrice; int256 resolvedPrice; uint256 expirationTime; uint256 reward; uint256 finalFee; }",
  "function getRequest(address requester, bytes32 identifier, uint256 timestamp, bytes ancillaryData) view returns (Request)",
  "function proposePrice(address requester, bytes32 identifier, uint256 timestamp, bytes ancillaryData, int256 price) returns (uint256)",
  "function disputePrice(address requester, bytes32 identifier, uint256 timestamp, bytes ancillaryData) returns (uint256)",
  "function stampAncillaryData(bytes ancillaryData, address requester) pure returns (bytes)",
]);

const votingAbi = parseAbi([
  "struct PriceRequest { bytes32 identifier; uint256 time; bytes ancillaryData; }",
  "struct RequestState { uint8 status; uint32 lastVotingRound; }",
  "function getPriceRequestStatuses(PriceRequest[] requests) view returns (RequestState[])",
  "function getCurrentRoundId() view returns (uint32)",
  "function getVotePhase() view returns (uint8)",
  "function getVoterFromDelegate(address caller) view returns (address)",
  "function voterStakes(address voter) view returns (uint128 stake, uint128 pendingUnstake, uint128 rewardsPaidPerToken, uint128 outstandingRewards, int128 unappliedSlash, uint64 nextIndexToProcess, uint64 unstakeTime, address delegate)",
  "function commitVote(bytes32 identifier, uint256 time, bytes ancillaryData, bytes32 commitment)",
  "function revealVote(bytes32 identifier, uint256 time, int256 price, bytes ancillaryData, int256 salt)",
  "function processResolvablePriceRequests()",
]);
const operatorAbi = parseAbi(["function finalizeEvent(bytes32 marketId)"]);

const identifier = toHex("YES_OR_NO_QUERY", { size: 32 });
const prices = { NO: 0n, YES: 10n ** 18n, UNKNOWN: 5n * 10n ** 17n };
export type OracleOutcome = keyof typeof prices;

export async function readOracle(market: Market, owner?: Address) {
  const config = await getApiClient().chainInfo();
  if (!config || config.chainId !== chain.id) throw new Error("Oracle deployment does not match the wallet chain");
  const adapter = contractAddress(market.umaCtfAdapter);
  const questionId = bytes32(market.oracleQuestionId);
  const oracle = contractAddress(config.optimisticOracle);
  const { timestamp, number } = await chainClient.getBlock();
  const opts = { blockNumber: number };
  const [question, ready] = await Promise.all([
    chainClient.readContract({ address: adapter, abi: adapterAbi, functionName: "getQuestion", args: [questionId], ...opts }),
    chainClient.readContract({ address: adapter, abi: adapterAbi, functionName: "ready", args: [questionId], ...opts }),
  ]);
  const args = [adapter, identifier, question.requestTimestamp, question.ancillaryData] as const;
  const request = await chainClient.readContract({ address: oracle, abi: oracleAbi, functionName: "getRequest", args, ...opts });
  const canPropose = timestamp >= BigInt(Math.floor(Date.parse(market.closesAt) / 1000)) &&
    !question.resolved && request.proposer === zeroAddress;
  const canChallenge = request.proposer !== zeroAddress && request.disputer === zeroAddress &&
    !request.settled && timestamp < request.expirationTime;
  const bond = request.requestSettings.bond + request.finalFee;
  const dvm = request.disputer !== zeroAddress && !request.settled && !question.resolved
    ? await readVoting(contractAddress(config.voting), oracle, args, request.expirationTime - question.liveness, number, owner)
    : undefined;
  return { adapter, questionId, oracle, args, question, request, ready, canPropose, canChallenge, bond, timestamp, dvm };
}

async function readVoting(
  voting: Address,
  oracle: Address,
  [adapter, , , ancillary]: readonly [Address, Hex, bigint, Hex],
  time: bigint,
  blockNumber: bigint,
  owner?: Address,
) {
  // Event-based OO requests vote on the proposal time and stamped ancillary data.
  const stamped = await chainClient.readContract({
    address: oracle, abi: oracleAbi, functionName: "stampAncillaryData", args: [ancillary, adapter], blockNumber,
  });
  const opts = { address: voting, abi: votingAbi, blockNumber } as const;
  const [states, round, phase, voter] = await Promise.all([
    chainClient.readContract({ ...opts, functionName: "getPriceRequestStatuses", args: [[{ identifier, time, ancillaryData: stamped }]] }),
    chainClient.readContract({ ...opts, functionName: "getCurrentRoundId" }),
    chainClient.readContract({ ...opts, functionName: "getVotePhase" }),
    owner ? chainClient.readContract({ ...opts, functionName: "getVoterFromDelegate", args: [owner] }) : undefined,
  ]);
  const stake = voter
    ? (await chainClient.readContract({ ...opts, functionName: "voterStakes", args: [voter] }))[0]
    : 0n;
  const { status, lastVotingRound } = states[0];
  const key = `predictmarket-vote:${chain.id}:${voting}:${time}:${keccak256(stamped)}:${round}:${voter ?? ""}`;
  return { voting, time, stamped, round, phase, status, lastVotingRound, voter, stake, key };
}

type VoteContext = NonNullable<Awaited<ReturnType<typeof readOracle>>["dvm"]>;
type SavedVote = { outcome: OracleOutcome; salt: string; committed?: boolean; revealed?: boolean };

export function savedVote(dvm: VoteContext): SavedVote | undefined {
  if (!dvm.voter) return;
  try {
    const raw = localStorage.getItem(dvm.key);
    if (!raw) return;
    const vote: SavedVote = JSON.parse(raw);
    if (Object.hasOwn(prices, vote.outcome) && /^\d+$/.test(vote.salt)) return vote;
  } catch {
    // A missing or unreadable local secret must not break the public oracle view.
  }
}

export type OracleAction =
  | { kind: "propose" | "commit"; outcome: OracleOutcome }
  | { kind: "dispute" | "resolve" | "process" | "reveal" | "finalize" };

export async function submitOracleAction(send: SendCall, owner: Address, market: Market, event: MarketEvent, action: OracleAction) {
  if (action.kind === "finalize") {
    await send(contractAddress(market.negRiskOperator), encodeFunctionData({
      abi: operatorAbi, functionName: "finalizeEvent", args: [bytes32(event.adapterMarketId)],
    }));
    return;
  }
  const view = await readOracle(market, owner);
  if (view.question.paused) throw new Error("This market is paused by the oracle administrator");
  if (action.kind === "propose" || action.kind === "dispute") {
    if (action.kind === "propose" ? !view.canPropose : !view.canChallenge) {
      throw new Error("The oracle request changed. Check its current phase before submitting.");
    }
    await approveCollateral(send, owner, view.request.currency, view.oracle, view.bond);
    await send(view.oracle, action.kind === "propose"
      ? encodeFunctionData({ abi: oracleAbi, functionName: "proposePrice", args: [...view.args, prices[action.outcome]] })
      : encodeFunctionData({ abi: oracleAbi, functionName: "disputePrice", args: view.args }));
    return;
  }
  if (action.kind === "resolve") {
    await send(view.adapter, encodeFunctionData({ abi: adapterAbi, functionName: "resolve", args: [view.questionId] }));
    return;
  }
  const dvm = view.dvm;
  if (!dvm) throw new Error("There is no active DVM request for this market");
  if (action.kind === "process") {
    await send(dvm.voting, encodeFunctionData({ abi: votingAbi, functionName: "processResolvablePriceRequests" }));
    return;
  }
  if (!dvm.voter || dvm.stake === 0n || dvm.status !== 1 || dvm.lastVotingRound !== dvm.round) {
    throw new Error("An active request and a staked UMA voter are required");
  }
  if (action.kind === "commit" && dvm.phase === 0) {
    const vote = savedVote(dvm) ?? {
      outcome: action.outcome,
      salt: (BigInt(toHex(crypto.getRandomValues(new Uint8Array(32)))) >> 1n).toString(),
    };
    localStorage.setItem(dvm.key, JSON.stringify(vote));
    const hash = keccak256(encodePacked(
      ["int256", "int256", "address", "uint256", "bytes", "uint256", "bytes32"],
      [prices[vote.outcome], BigInt(vote.salt), dvm.voter, dvm.time, dvm.stamped, BigInt(dvm.round), identifier],
    ));
    await send(dvm.voting, encodeFunctionData({ abi: votingAbi, functionName: "commitVote", args: [identifier, dvm.time, dvm.stamped, hash] }));
    localStorage.setItem(dvm.key, JSON.stringify({ ...vote, committed: true }));
  } else if (action.kind === "reveal" && dvm.phase === 1) {
    const vote = savedVote(dvm);
    if (!vote || vote.revealed) throw new Error("No unrevealed vote is saved in this browser for this round");
    await send(dvm.voting, encodeFunctionData({
      abi: votingAbi, functionName: "revealVote", args: [identifier, dvm.time, prices[vote.outcome], dvm.stamped, BigInt(vote.salt)],
    }));
    localStorage.setItem(dvm.key, JSON.stringify({ ...vote, revealed: true }));
  } else {
    throw new Error("The voting phase changed. Refresh and check the active round.");
  }
}
