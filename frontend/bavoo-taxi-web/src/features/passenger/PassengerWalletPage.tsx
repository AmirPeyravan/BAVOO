import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus, ArrowDownLeft, ArrowUpRight } from "lucide-react";
import { MobileShell } from "@/layouts/MobileShell";
import { StatefulButton } from "@/components/motion/button/stateful";
import { toast } from "@/components/motion/animated-toast-stack";
import { apiFetch, formatMoney } from "@/services/api";

export function PassengerWalletPage() {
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
      <div className="p-4 space-y-4">
        <div className="rounded-2xl bg-neutral-900 text-white p-5 space-y-4">
          <div className="flex items-center justify-between">
            <span className="text-xs text-neutral-400">Bavoo Taxi Balance</span>
            <span className="text-[11px] px-2 py-0.5 rounded-full bg-white/10">Internal Wallet</span>
          </div>
          <p className="text-3xl font-bold tracking-tight">
            {formatMoney(data?.balance_minor ?? 0, data?.currency ?? "USD")}
          </p>
          <StatefulButton
            variant="secondary"
            className="w-full h-10 rounded-xl"
            state={topup.isPending ? "loading" : "idle"}
            icon={<Plus className="h-4 w-4" />}
            onClick={() => topup.mutate()}
          >
            Add $25.00 (Sandbox)
          </StatefulButton>
        </div>

        <div className="space-y-2">
          <h3 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">Ledger History</h3>
          {(data?.entries ?? []).length === 0 ? (
            <p className="text-xs text-muted-foreground py-6 text-center">No wallet transactions yet.</p>
          ) : (
            <div className="space-y-2">
              {(data?.entries ?? []).map((e) => (
                <div
                  key={e.id}
                  className="flex items-center justify-between p-3 rounded-xl border border-border bg-card text-sm"
                >
                  <div className="flex items-center gap-2.5">
                    {e.direction === "CREDIT" ? (
                      <ArrowDownLeft className="h-4 w-4 text-emerald-600" />
                    ) : (
                      <ArrowUpRight className="h-4 w-4 text-rose-600" />
                    )}
                    <span className="text-xs font-medium">{e.description}</span>
                  </div>
                  <span className={`font-semibold text-xs ${e.direction === "CREDIT" ? "text-emerald-600" : ""}`}>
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
