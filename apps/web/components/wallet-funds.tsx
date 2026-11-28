"use client";

import { useQuery } from "@tanstack/react-query";
import { getApiClient, isMockMode } from "@/lib/client";
import { formatAmount } from "@/lib/format";
import { useWallet } from "@/lib/wallet";

export function WalletFunds() {
  const { status, address, sponsored } = useWallet();
  const signedIn = status === "signed-in";
  const { data } = useQuery({
    queryKey: ["positions", address],
    queryFn: () => getApiClient().positions(),
    enabled: signedIn,
    refetchInterval: isMockMode() ? false : 8000,
  });

  if (!signedIn) return null;
  const wallet = data?.find((a) => a.accountKind === "EOA");
  const trading = data?.find((a) => a.accountKind === "SMART_ACCOUNT");
  return (
    <div className="flex items-center gap-2.5 sm:gap-3">
      <Balance label={sponsored ? "Wallet" : "MockUSD"} account="Wallet" units={wallet?.collateral} />
      {sponsored && <Balance label="Trading" account="Trading wallet" units={trading?.collateral} />}
    </div>
  );
}

function Balance({ label, account, units }: { label: string; account: string; units?: string }) {
  return (
    <div className="flex flex-col items-end leading-tight" aria-label={`${account} MockUSD balance`} role="status" title={`${account} balance in MockUSD`}>
      <span className="tnum text-[13px] font-semibold text-ink">{units !== undefined ? formatAmount(units, 2, 2) : "-"}</span>
      <span className="text-[10px] text-ink-2">{label}</span>
    </div>
  );
}
