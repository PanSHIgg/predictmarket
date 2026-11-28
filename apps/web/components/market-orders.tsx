"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { getApiClient } from "@/lib/client";
import { formatShares, formatTick, shortHash } from "@/lib/format";
import { SIDE_BUY, type OrderStatus } from "@/lib/types";
import { useWallet } from "@/lib/wallet";
import { Button, Spinner } from "./ui";

/**
 * The user's orders in this market with cancel. Shares are split into the four
 * documented buckets: unmatched (resting), pending (in settlement), confirmed
 * (on-chain), closed-unfilled — they always add up to the signed total.
 */
export function MarketOrders({ marketId }: { marketId: string }) {
  const api = getApiClient();
  const { status, address } = useWallet();
  const queryClient = useQueryClient();
  const signedIn = status === "signed-in";

  const { data: orders, isLoading, isError, refetch } = useQuery({
    queryKey: ["orders", address, marketId],
    queryFn: () => api.listOrders({ marketId }),
    enabled: signedIn,
    refetchInterval: 30_000,
  });

  const cancel = useMutation({
    mutationFn: (orderHash: string) => api.cancelOrder(orderHash),
    onSuccess: (r) => {
      toast.success("Resting shares cancelled", {
        description:
          BigInt(r.pendingShares) > 0n
            ? "Shares already in settlement cannot be cancelled — they will confirm or fail on-chain."
            : undefined,
      });
      void queryClient.invalidateQueries({ queryKey: ["orders", address] });
      void queryClient.invalidateQueries({ queryKey: ["positions", address] });
    },
    onError: (e) => toast.error("Cancel failed", { description: e instanceof Error ? e.message : undefined }),
  });

  if (!signedIn) return null;
  const open = orders?.filter((o) => o.openState === "OPEN") ?? [];
  const closed = orders?.filter((o) => o.openState !== "OPEN") ?? [];

  return (
    <section className="overflow-x-auto rounded-xl border border-line bg-raised">
      <header className="border-b border-line px-4 py-2.5">
        <h2 className="text-[13px] font-medium text-ink-2">Your orders in this market</h2>
      </header>
      {isLoading ? (
        <div className="px-4 py-8 text-center text-xs text-ink-2">Loading orders...</div>
      ) : isError ? (
        <div role="status" className="px-4 py-8 text-center text-xs text-ink-2">
          Orders could not load. <button className="underline" onClick={() => void refetch()}>Retry</button>
        </div>
      ) : open.length === 0 && closed.length === 0 ? (
        <div className="px-4 py-8 text-center text-xs text-ink-3">No orders yet — your resting and filled orders appear here</div>
      ) : (
        <table className="w-full text-[13px]">
          <thead>
            <tr className="tnum border-b border-line text-left text-[11px] text-ink-3">
              <th className="px-4 py-2 font-medium">Order</th>
              <th className="py-2 font-medium">Side</th>
              <th className="py-2 text-right font-medium">YES price</th>
              <th className="py-2 text-right font-medium">Resting</th>
              <th className="py-2 text-right font-medium">In settlement</th>
              <th className="py-2 text-right font-medium">Confirmed</th>
              <th className="px-4 py-2" />
            </tr>
          </thead>
          <tbody>
            {[...open, ...closed].map((o) => (
              <OrderRow key={o.orderHash} order={o} onCancel={() => cancel.mutate(o.orderHash)} cancelling={cancel.isPending} />
            ))}
          </tbody>
        </table>
      )}
    </section>
  );
}

function OrderRow({
  order,
  onCancel,
  cancelling,
}: {
  order: OrderStatus;
  onCancel: () => void;
  cancelling: boolean;
}) {
  const buying = order.side === SIDE_BUY;
  const resting = BigInt(order.unmatchedShares);
  const pending = BigInt(order.pendingShares);
  return (
    <tr className="border-b border-line/60 last:border-0">
      <td className="tnum px-4 py-2.5 text-ink-3" title={order.orderHash}>
        {shortHash(order.orderHash, 5)}
      </td>
      <td className="py-2.5">
        <span className={`text-[12px] font-medium ${buying ? "text-yes" : "text-no"}`}>
          {buying ? "Buy" : "Sell"} {order.outcomeLabel}
        </span>
      </td>
      <td className="tnum py-2.5 text-right text-ink">{formatTick(order.yesPriceTick)}</td>
      <td className="tnum py-2.5 text-right text-ink">{formatShares(order.unmatchedShares)}</td>
      <td className="tnum py-2.5 text-right">
        {pending > 0n ? (
          <span className="inline-flex items-center justify-end gap-1.5 text-warn">
            <Spinner className="h-3 w-3" />
            {formatShares(order.pendingShares)}
          </span>
        ) : (
          <span className="text-ink-3">—</span>
        )}
      </td>
      <td className="tnum py-2.5 text-right text-ink-2">{formatShares(order.confirmedShares)}</td>
      <td className="px-4 py-2.5 text-right">
        {order.openState === "OPEN" && resting > 0n && (
          <Button variant="ghost" size="sm" className="h-7 px-2 text-xs" onClick={onCancel} disabled={cancelling}>
            Cancel
          </Button>
        )}
      </td>
    </tr>
  );
}
