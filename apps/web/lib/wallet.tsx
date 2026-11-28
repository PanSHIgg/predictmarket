"use client";

import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { createWalletClient, custom, http, type Account, type WalletClient } from "viem";
import { privateKeyToAccount } from "viem/accounts";
import { anvil } from "viem/chains";
import { getApiClient } from "./client";
import type { Order, SigningDomain } from "./types";

/**
 * Well-known Anvil test keys — local development only, never real funds.
 * The demo storyline uses Alice and Bob; Carol tests multi-account views.
 */
export const TEST_ACCOUNTS = [
  {
    label: "Alice",
    address: "0x70997970C51812dc3A010C7d01b50e0d17dc79C8",
    key: "0x59c6995e998f97a5a0044966f0945389dc9e86dae88c7a8412f4603b6b78690d",
  },
  {
    label: "Bob",
    address: "0x3C44CdDdB6a900fa2b585dd299e03d12FA4293BC",
    key: "0x5de4111add95ad8d538d9a185d4e37c4773a66b35e16e30d1563c8d71e1950623",
  },
  {
    label: "Carol",
    address: "0x90F79bf6EB2c4f870365E785982E1f101E93b906",
    key: "0x7c852118294e51e653712a81e05800f419141751be58f605c371e15141b007a6",
  },
] as const;

/**
 * Wallet session: EIP-1193 connect on the local Anvil chain (31337) plus the
 * SIWE-style challenge/session handshake from API_DESIGN.md §2. Connecting and
 * signing in are one flow — nothing in the app is usable without a session,
 * and splitting them would only add a click.
 */

export type WalletStatus =
  | "no-injected"
  | "disconnected"
  | "connecting"
  | "connected"
  | "signing-in"
  | "signed-in";

interface WalletState {
  status: WalletStatus;
  address: string | null;
  chainId: number | null;
  error: string | null;
  testAccountLabel: string | null;
  connect: () => Promise<void>;
  connectTestAccount: (index: number) => Promise<void>;
  disconnect: () => Promise<void>;
  signOrder: (order: Order, domain: SigningDomain) => Promise<string>;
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
  const [status, setStatus] = useState<WalletStatus>("disconnected");
  const [address, setAddress] = useState<string | null>(null);
  const [chainId, setChainId] = useState<number | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [client, setClient] = useState<WalletClient | null>(null);
  const [testAccountLabel, setTestAccountLabel] = useState<string | null>(null);

  useEffect(() => {
    if (typeof window !== "undefined" && !window.ethereum) setStatus("no-injected");
  }, []);

  const connect = useCallback(async () => {
    setError(null);
    const eth = window.ethereum;
    if (!eth) {
      setStatus("no-injected");
      return;
    }
    setStatus("connecting");
    try {
      const accounts = (await eth.request({ method: "eth_requestAccounts" })) as string[];
      if (!accounts?.length) throw new Error("wallet returned no accounts");
      const walletClient = createWalletClient({
        account: accounts[0] as `0x${string}`,
        chain: anvil,
        transport: custom(eth as Parameters<typeof custom>[0]),
      });
      // the local stack only exists on anvil 31337; nudge the wallet onto it
      const currentChain = await walletClient.getChainId();
      if (currentChain !== anvil.id) {
        try {
          await walletClient.switchChain({ id: anvil.id });
        } catch {
          await walletClient.addChain({ chain: anvil });
          await walletClient.switchChain({ id: anvil.id });
        }
      }
      const account = accounts[0] as `0x${string}`;
      setClient(walletClient);
      setAddress(account);
      setChainId(anvil.id);

      // SIWE session handshake
      setStatus("signing-in");
      const api = getApiClient();
      const challenge = await api.challenge(account, anvil.id);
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
    if (!test) return;
    setStatus("connecting");
    try {
      const account = privateKeyToAccount(test.key as `0x${string}`);
      const walletClient = createWalletClient({
        account,
        chain: anvil,
        transport: http(anvil.rpcUrls.default.http[0]),
      });
      setClient(walletClient);
      setAddress(account.address);
      setChainId(anvil.id);
      setTestAccountLabel(test.label);
      setStatus("signing-in");
      const api = getApiClient();
      const challenge = await api.challenge(account.address, anvil.id);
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
    } catch {
      /* session may already be gone */
    }
    setStatus(window.ethereum ? "disconnected" : "no-injected");
    setAddress(null);
    setClient(null);
    setTestAccountLabel(null);
  }, []);

  const signOrder = useCallback(
    async (order: Order, domain: SigningDomain): Promise<string> => {
      if (!client || !address) throw new Error("wallet not connected");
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
    [client, address],
  );

  const value = useMemo(
    () => ({ status, address, chainId, error, testAccountLabel, connect, connectTestAccount, disconnect, signOrder }),
    [status, address, chainId, error, testAccountLabel, connect, connectTestAccount, disconnect, signOrder],
  );

  return <WalletContext.Provider value={value}>{children}</WalletContext.Provider>;
}

export function useWallet(): WalletState {
  const ctx = useContext(WalletContext);
  if (!ctx) throw new Error("useWallet must be used inside WalletProvider");
  return ctx;
}
