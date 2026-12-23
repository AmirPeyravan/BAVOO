import { useNavigate } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowDownLeft, ArrowUpRight } from "lucide-react";
import { MobileShell } from "@/layouts/MobileShell";
import { WalletCard } from "@/components/motion/wallet-card";
import { toast } from "@/components/motion/animated-toast-stack";
import { apiFetch, formatMoney } from "@/services/api";

export function PassengerWalletPage() {
  const navigate = useNavigate();
  const qc = useQueryClient();
  const { data } = useQuery({
    queryKey: ["wallet-me"],
    queryFn: () =>
      apiFetch<{
        wallet_id: string;
        currency: string;
        balance_minor: number;
        entries: { id: string; direction: string; amount_minor: number; currency: string; description: string }[];
      }>("/api/v1/payments/wallet/me"),
  });

  const topup = useMutation({
    mutationFn: () =>
      apiFetch("/api/v1/payments/wallet/topup", {
        method: "POST",
        headers: { "Idempotency-Key": `topup-${crypto.randomUUID()}` },
        body: JSON.stringify({ amount_minor: 2500 }),
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["wallet-me"] });
      toast.success("Added $25.00 to Taxi Wallet");
    },
    onError: (e: any) => toast.error(e?.message || "Top-up failed"),
  });

  return (
    <MobileShell mode="passenger" title="Taxi Wallet">
      <div className="p-4 space-y-5 flex flex-col items-center">
        <WalletCard
          className="max-w-full bg-card"
          accounts={[
            {
              id: "taxi-wallet",
              name: "Bavoo Taxi Wallet",
              address: data?.wallet_id ? `${data.wallet_id.slice(0, 12)}…` : "initializing",
            },
          ]}
          balance={(data?.balance_minor ?? 0) / 100}
          balancePrefix="$"
          onSend={() => navigate("/passenger")}
          onDeposit={() => topup.mutate()}
          onSwap={() => navigate("/passenger/history")}
          onBuy={() => toast.info("Sandbox card is active for payments")}
          labels={{
            send: "Pay Ride",
            deposit: "Top Up $25",
            swap: "History",
            buy: "Cards",
          }}
        />

        <div className="w-full space-y-2">
          <h3 className="text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">Ledger History</h3>
          {(data?.entries ?? []).length === 0 ? (
            <p className="text-xs text-muted-foreground py-6 text-center rounded-2xl border border-dashed border-border">
              No wallet transactions yet.
            </p>
          ) : (
            <div className="space-y-2">
              {(data?.entries ?? []).map((e) => (
                <div
                  key={e.id}
                  className="flex items-center justify-between p-3.5 rounded-2xl border border-border bg-card text-sm"
                >
                  <div className="flex items-center gap-2.5">
                    {e.direction === "CREDIT" ? (
                      <ArrowDownLeft className="h-4 w-4 text-success shrink-0" />
                    ) : (
                      <ArrowUpRight className="h-4 w-4 text-destructive shrink-0" />
                    )}
                    <span className="text-xs font-medium">{e.description}</span>
                  </div>
                  <span className={`font-semibold text-xs ${e.direction === "CREDIT" ? "text-success" : ""}`}>
                    {e.direction === "CREDIT" ? "+" : "-"}
                    {formatMoney(e.amount_minor, e.currency)}
                  </span>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </MobileShell>
  );
}
