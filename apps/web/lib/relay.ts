import { keccak256, type Address, type Hex, type WalletClient } from "viem";
import { ApiRequestError, type ApiClient } from "./api";
import { chain, chainClient } from "./chain";
import { contractAddress } from "./chain-actions";
import type { RelayResult, WalletInfo } from "./types";

const callTypes = {
  WalletCall: [
    { name: "target", type: "address" },
    { name: "dataHash", type: "bytes32" },
    { name: "nonce", type: "uint256" },
    { name: "deadline", type: "uint256" },
    { name: "relayer", type: "address" },
  ],
} as const;

async function waitForRelay(api: ApiClient, result: RelayResult) {
  const end = Date.now() + 120_000;
  while (true) {
    if (result.status === "CONFIRMED" && result.txHash) return result.txHash as Hex;
    if (result.status === "FAILED") throw new Error(result.reason || "The sponsored operation did not execute");
    if (Date.now() >= end) throw new Error(`Still waiting for the relayer (${result.requestId.slice(0, 10)}...). Do not resubmit yet.`);
    await new Promise((resolve) => setTimeout(resolve, 1000));
    try {
      result = await api.relayStatus(result.requestId);
    } catch (error) {
      if (error instanceof ApiRequestError && error.status < 500) throw error;
      // The accepted request stays queued even if a status read fails.
    }
  }
}

export async function relayWalletCall(api: ApiClient, client: WalletClient, funding: string, target: Address, data: Hex) {
  const account = client.account;
  if (!account) throw new Error("Reconnect your wallet to sign");
  const verify = (wallet: WalletInfo) => {
    if (wallet.owner.toLowerCase() !== account.address.toLowerCase() ||
        wallet.account.toLowerCase() !== funding.toLowerCase() ||
        wallet.signingDomain.verifyingContract.toLowerCase() !== funding.toLowerCase() ||
        wallet.signingDomain.chainId !== chain.id) {
      throw new Error("The signing wallet does not own this trading account");
    }
    if (!wallet.sponsorshipAvailable || !wallet.relayers.length) {
      throw new Error("Relayer sponsorship is temporarily unavailable. No transaction was sent from your wallet.");
    }
    return wallet;
  };
  let wallet = verify(await api.walletInfo());
  if (!wallet.deployed) {
    await waitForRelay(api, await api.relayDeploy());
    wallet = verify(await api.walletInfo());
    if (!wallet.deployed) throw new Error("Trading wallet deployment is not available yet");
  }
  const relayer = contractAddress(wallet.relayers[0]);
  const nonce = BigInt(wallet.nonce);
  const deadline = (await chainClient.getBlock()).timestamp + 600n;
  const signature = await client.signTypedData({
    account,
    domain: { ...wallet.signingDomain, verifyingContract: contractAddress(wallet.account) },
    types: callTypes,
    primaryType: "WalletCall",
    message: { target, dataHash: keccak256(data), nonce, deadline, relayer },
  });
  const hash = await waitForRelay(api, await api.relayCall({
    account: wallet.account, target, data, nonce: nonce.toString(), deadline: deadline.toString(), relayer, signature,
  }));
  const receipt = await chainClient.getTransactionReceipt({ hash });
  if (receipt.status !== "success" || receipt.from.toLowerCase() !== relayer.toLowerCase() ||
      receipt.to?.toLowerCase() !== funding.toLowerCase()) {
    throw new Error("Could not verify the sponsored transaction receipt");
  }
  return receipt;
}
