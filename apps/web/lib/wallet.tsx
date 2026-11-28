"use client";

import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { createWalletClient, custom, http, publicActions, type Account, type Address, type Hex, type TransactionReceipt, type WalletClient } from "viem";
import { mnemonicToAccount } from "viem/accounts";
import { chain, chainClient, chainRpcUrl, isLocalChain } from "./chain";
import { getApiClient, isMockMode } from "./client";
import { relayWalletCall } from "./relay";
import type { Order, SigningDomain, WalletInfo } from "./types";

/**
 * Well-known Anvil test keys — local development only, never real funds.
 * The demo storyline uses Alice and Bob; Carol tests multi-account views.
 */
export const TEST_ACCOUNTS = [
  {
    label: "Alice",
    address: "0x70997970C51812dc3A010C7d01b50e0d17dc79C8",
    index: 1,
  },
  {
    label: "Bob",
    address: "0x3C44CdDdB6a900fa2b585dd299e03d12FA4293BC",
    index: 2,
  },
  {
    label: "Carol",
    address: "0x90F79bf6EB2c4f870365E785982E1f101E93b906",
    index: 3,
  },
  {
    label: "UMA voter 1",
    address: "0x9965507D1a55bcC2695C58ba16FB37d819B0A4dc",
    index: 5,
  },
  {
    label: "UMA voter 2",
    address: "0x976EA74026E726554dB657fA54763abd0C3a0aa9",
    index: 6,
  },
] as const;

export const testAccountsEnabled = isMockMode() || (
  process.env.NEXT_PUBLIC_ENABLE_TEST_ACCOUNTS === "true" && isLocalChain
);

function testClient(test: (typeof TEST_ACCOUNTS)[number]) {
  const account = mnemonicToAccount("test test test test test test test test test test test junk", { addressIndex: test.index });
  return createWalletClient({ account, chain, transport: http(chainRpcUrl) });
}

function injectedClient(provider: NonNullable<Window["ethereum"]>, address: string) {
  return createWalletClient({
    account: address as `0x${string}`,
    chain,
    transport: custom(provider as Parameters<typeof custom>[0]),
  });
}

/**
 * Wallet session: EIP-1193 connect on the local Anvil chain (31337) plus the
 * SIWE-style challenge/session handshake from API_DESIGN.md §2. Connecting and
 * signing in are one flow — nothing in the app is usable without a session,
 * and splitting them would only add a click.
 */

export type WalletStatus =
  | "no-injected"
  | "restoring"
  | "disconnected"
  | "connecting"
  | "connected"
  | "signing-in"
  | "signed-in";

export type SendCall = (to: Address, data: Hex) => Promise<TransactionReceipt>;
export type FundingMode = "sponsored" | "direct";

interface WalletState {
  status: WalletStatus;
  address: string | null;
  chainId: number | null;
  error: string | null;
  canSign: boolean;
  testAccountLabel: string | null;
  connect: () => Promise<void>;
  connectTestAccount: (index: number) => Promise<void>;
  disconnect: () => Promise<boolean>;
  signOrder: (order: Order, domain: SigningDomain) => Promise<string>;
  sendCall: SendCall;
  sponsored: boolean;
  fundingAddress: string | null;
  walletInfo?: WalletInfo;
  setFundingMode: (mode: FundingMode) => void;
}

const WalletContext = createContext<WalletState | null>(null);

const ORDER_TYPES = {
  Order: [
    { name: "salt", type: "uint256" },
    { name: "maker", type: "address" },
    { name: "tokenId", type: "uint256" },
    { name: "side", type: "uint8" },
    { name: "makerAmount", type: "uint256" },
    { name: "takerAmount", type: "uint256" },
    { name: "deadline", type: "uint256" },
    { name: "maxFeeRateBps", type: "uint16" },
  ],
} as const;

declare global {
  interface Window {
    ethereum?: {
      request: (args: { method: string; params?: unknown[] | object }) => Promise<unknown>;
      on?: (event: string, cb: (...args: unknown[]) => void) => void;
      removeListener?: (event: string, cb: (...args: unknown[]) => void) => void;
    };
  }
}

export function WalletProvider({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient();
  const [status, setStatus] = useState<WalletStatus>("restoring");
  const [address, setAddress] = useState<string | null>(null);
  const [chainId, setChainId] = useState<number | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [client, setClient] = useState<WalletClient | null>(null);
  const [testAccountLabel, setTestAccountLabel] = useState<string | null>(null);
  const [mode, setFundingMode] = useState<FundingMode>("sponsored");
  const sponsored = !isMockMode() && mode === "sponsored";
  const { data: walletInfo } = useQuery({
    queryKey: ["wallet-info", address],
    queryFn: () => getApiClient().walletInfo(),
    enabled: !isMockMode() && status === "signed-in" && !!address,
  });
  const fundingAddress = sponsored ? walletInfo?.account ?? null : address;

  const clearSession = useCallback(() => {
    setStatus(window.ethereum ? "disconnected" : "no-injected");
    setAddress(null);
    setChainId(null);
    setClient(null);
    setTestAccountLabel(null);
    setFundingMode("sponsored");
  }, []);

  useEffect(() => {
    let disposed = false;
    async function restore() {
      try {
        const session = isMockMode() ? null : await getApiClient().session();
        if (disposed) return;
        if (!session) {
          clearSession();
          return;
        }
        const test = testAccountsEnabled && TEST_ACCOUNTS.find((a) => a.address.toLowerCase() === session.wallet.toLowerCase());
        let signer: WalletClient | null = test ? testClient(test) : null;
        const provider = window.ethereum;
        if (!signer && provider) {
          try {
            const accounts = await provider.request({ method: "eth_accounts" }) as string[];
            if (accounts[0]?.toLowerCase() === session.wallet.toLowerCase()) {
              const candidate = injectedClient(provider, accounts[0]);
              if (await candidate.getChainId() === chain.id) signer = candidate;
            }
          } catch {
            // A valid cookie can still restore a read-only session.
          }
        }
        if (disposed) return;
        setAddress(session.wallet);
        setClient(signer);
        setTestAccountLabel(test ? test.label : null);
        setChainId(chain.id);
        setStatus("signed-in");
      } catch {
        if (!disposed) clearSession();
      }
    }
    void restore();
    return () => { disposed = true; };
  }, [clearSession]);

  useEffect(() => {
    if (status !== "signed-in" || !address) return;
    const lists = ["orders", "fills", "positions"].map((key) => ({ queryKey: [key, address] }));
    let disposed = false;
    let pending: ReturnType<typeof setTimeout> | undefined;
    const refresh = () => {
      if (pending !== undefined) return;
      pending = setTimeout(async () => {
        pending = undefined;
        // Refetch even if the initial request started before the committed update.
        await Promise.all(lists.map((filters) => queryClient.cancelQueries(filters)));
        if (!disposed) {
          for (const filters of lists) void queryClient.invalidateQueries(filters);
        }
      }, 50);
    };
    const unsubscribe = getApiClient().subscribeUser({
      onReady: refresh,
      onUpdate: refresh,
      onSessionEnded: clearSession,
    });
    return () => {
      disposed = true;
      clearTimeout(pending);
      unsubscribe();
    };
  }, [address, clearSession, queryClient, status]);

  useEffect(() => {
    const provider = window.ethereum;
    if (status !== "signed-in" || !provider || testAccountLabel) return;
    const resetSigner = () => setClient(null);
    provider.on?.("accountsChanged", resetSigner);
    provider.on?.("chainChanged", resetSigner);
    return () => {
      provider.removeListener?.("accountsChanged", resetSigner);
      provider.removeListener?.("chainChanged", resetSigner);
    };
  }, [status, testAccountLabel]);

  const connect = useCallback(async () => {
    setError(null);
    const eth = window.ethereum;
    if (!eth) {
      setStatus("no-injected");
      setError("No browser wallet detected. Install a wallet extension or choose a local test wallet.");
      return;
    }
    setStatus("connecting");
    try {
      const accounts = (await eth.request({ method: "eth_requestAccounts" })) as string[];
      if (!accounts?.length) throw new Error("wallet returned no accounts");
      const walletClient = injectedClient(eth, accounts[0]);
      // the local stack only exists on anvil 31337; nudge the wallet onto it
      const currentChain = await walletClient.getChainId();
      if (currentChain !== chain.id) {
        try {
          await walletClient.switchChain({ id: chain.id });
        } catch {
          await walletClient.addChain({ chain });
          await walletClient.switchChain({ id: chain.id });
        }
      }
      const account = accounts[0] as `0x${string}`;
      setTestAccountLabel(null);
      setFundingMode("sponsored");
      setClient(walletClient);
      setAddress(account);
      setChainId(chain.id);

      // SIWE session handshake
      setStatus("signing-in");
      const api = getApiClient();
      const challenge = await api.challenge(account, chain.id);
      const signature = await walletClient.signMessage({ account, message: challenge.message });
      await api.createSession(challenge.message, signature);
      setStatus("signed-in");
    } catch (e) {
      setStatus("disconnected");
      setError(e instanceof Error ? e.message : "connection failed");
    }
  }, []);

  /**
   * Local test accounts sign in-process with well-known Anvil keys — the only
   * way to use the app without a browser wallet on the disposable local chain.
   * Keys never leave the page and control worthless test collateral only.
   */
  const connectTestAccount = useCallback(async (index: number) => {
    setError(null);
    const test = TEST_ACCOUNTS[index];
    if (!test || !testAccountsEnabled) return;
    setStatus("connecting");
    try {
      const walletClient = testClient(test);
      const account = walletClient.account;
      setClient(walletClient);
      setAddress(account.address);
      setChainId(chain.id);
      setTestAccountLabel(test.label);
      setFundingMode("sponsored");
      setStatus("signing-in");
      const api = getApiClient();
      const challenge = await api.challenge(account.address, chain.id);
      const signature = await walletClient.signMessage({ account, message: challenge.message });
      await api.createSession(challenge.message, signature);
      setStatus("signed-in");
    } catch (e) {
      setStatus("disconnected");
      setError(e instanceof Error ? e.message : "connection failed");
    }
  }, []);

  const disconnect = useCallback(async () => {
    try {
      await getApiClient().endSession();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Could not sign out");
      return false;
    }
    setError(null);
    clearSession();
    return true;
  }, [clearSession]);

  const signOrder = useCallback(
    async (order: Order, domain: SigningDomain): Promise<string> => {
      if (status !== "signed-in" || !client || !address) throw new Error("Reconnect your wallet to sign");
      if (domain.chainId !== chain.id) throw new Error("Market chain does not match the configured wallet chain");
      if (order.maker.toLowerCase() !== fundingAddress?.toLowerCase()) throw new Error("The active funding account changed");
      // the client carries its account at construction: an address for injected
      // wallets (JSON-RPC signs in the wallet) or a local account object for
      // test accounts (signs in-process, never touching the network)
      return client.signTypedData({
        // always set at construction: a local Account for test accounts or a
        // plain address for injected wallets
        account: client.account as `0x${string}` | Account,
        domain: {
          name: domain.name,
          version: domain.version,
          chainId: domain.chainId,
          verifyingContract: domain.verifyingContract as `0x${string}`,
        },
        types: ORDER_TYPES,
        primaryType: "Order",
        message: {
          salt: BigInt(order.salt),
          maker: order.maker as `0x${string}`,
          tokenId: BigInt(order.tokenId),
          side: order.side,
          makerAmount: BigInt(order.makerAmount),
          takerAmount: BigInt(order.takerAmount),
          deadline: BigInt(order.deadline),
          maxFeeRateBps: order.maxFeeRateBps,
        },
      });
    },
    [client, address, status, fundingAddress],
  );

  const sendCall = useCallback<SendCall>(async (to, data) => {
    const account = client?.account;
    if (status !== "signed-in" || !client || !account) throw new Error("Connect your wallet to send a transaction");
    if (isMockMode() || !isLocalChain) throw new Error("Wallet transactions are only enabled on the local test chain");
    const config = await getApiClient().chainInfo();
    if (config?.chainId !== chain.id || await client.getChainId() !== chain.id ||
        await chainClient.getChainId() !== chain.id) throw new Error("Wallet, RPC and API must use the same local chain");
    const blockNumber = BigInt(config.confirmedBlock);
    const block = await chainClient.getBlock({ blockNumber });
    if (block.hash !== config.confirmedHash ||
        (account.type === "json-rpc" &&
          (await client.extend(publicActions).getBlock({ blockNumber })).hash !== block.hash)) {
      throw new Error("The wallet network must point to the same Anvil instance as the app");
    }
    if (account.type === "json-rpc" && (await client.getAddresses())[0]?.toLowerCase() !== account.address.toLowerCase()) {
      throw new Error("Reconnect the active wallet before sending a transaction");
    }
    if (sponsored) {
      if (!fundingAddress) throw new Error("Trading wallet metadata is not available yet");
      return relayWalletCall(getApiClient(), client, fundingAddress, to, data);
    }
    await chainClient.call({ account: account.address, to, data });
    const hash = await client.sendTransaction({ to, data, account, chain });
    const receipt = await chainClient.waitForTransactionReceipt({ hash, timeout: 60_000 });
    if (receipt.status !== "success") throw new Error("The transaction reverted on-chain");
    for (let i = 0; i < 40; i++) {
      try {
        const latest = await getApiClient().chainInfo();
        if (latest && BigInt(latest.confirmedBlock) >= receipt.blockNumber) {
          const block = await chainClient.getBlock({ blockNumber: receipt.blockNumber });
          if (block.hash === receipt.blockHash) return receipt;
        }
      } catch {
        // The indexer may be between canonical snapshots.
      }
      await new Promise((resolve) => setTimeout(resolve, 1_000));
    }
    throw new Error(`Transaction mined (${hash.slice(0, 10)}...), but the API has not confirmed its block yet. Do not resubmit.`);
  }, [client, status, sponsored, fundingAddress]);

  const value = useMemo(
    () => ({
      status, address, chainId, error, canSign: !!client && status === "signed-in", testAccountLabel,
      connect, connectTestAccount, disconnect, signOrder, sendCall, sponsored, fundingAddress, walletInfo, setFundingMode,
    }),
    [status, address, chainId, error, client, testAccountLabel, connect, connectTestAccount, disconnect,
      signOrder, sendCall, sponsored, fundingAddress, walletInfo],
  );

  return <WalletContext.Provider value={value}>{children}</WalletContext.Provider>;
}

export function useWallet(): WalletState {
  const ctx = useContext(WalletContext);
  if (!ctx) throw new Error("useWallet must be used inside WalletProvider");
  return ctx;
}
