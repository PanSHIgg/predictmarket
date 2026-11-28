import { createPublicClient, defineChain, http } from "viem";

/**
 * Chain configuration is environment-driven, never hardcoded per call site.
 * The defaults match the compose Anvil service; the worktree-isolated stack
 * documented in the root .env.example uses chain port 58545 instead.
 *
 * NEXT_PUBLIC_* values are inlined at build time — rebuild after changing.
 */
export const chainId = Number(process.env.NEXT_PUBLIC_CHAIN_ID ?? 31337);
export const chainRpcUrl = process.env.NEXT_PUBLIC_CHAIN_RPC_URL ?? "http://127.0.0.1:8545";

if (!Number.isInteger(chainId) || chainId <= 0) {
  throw new Error(`NEXT_PUBLIC_CHAIN_ID must be a positive integer, got ${process.env.NEXT_PUBLIC_CHAIN_ID}`);
}

export const chain = defineChain({
  id: chainId,
  name: "Anvil Local",
  nativeCurrency: { name: "Ether", symbol: "ETH", decimals: 18 },
  rpcUrls: { default: { http: [chainRpcUrl] } },
  testnet: true,
});

export const chainClient = createPublicClient({ chain, transport: http(chainRpcUrl) });

function loopback(value: string) {
  try {
    return ["localhost", "127.0.0.1", "[::1]"].includes(new URL(value).hostname);
  } catch {
    return false;
  }
}

export const isLocalChain = chain.id === 31337 &&
  loopback(chainRpcUrl) &&
  loopback(process.env.NEXT_PUBLIC_API_BASE ?? "http://127.0.0.1:8080");
