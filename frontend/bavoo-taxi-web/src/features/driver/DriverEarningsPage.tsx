import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Landmark, Plus } from "lucide-react";
import { MobileShell } from "@/layouts/MobileShell";
import { Input } from "@/components/motion/input";
import { Button } from "@/components/motion/button";
import { toast } from "@/components/motion/animated-toast-stack";
import { apiFetch, formatMoney } from "@/services/api";

export function DriverEarningsPage() {
  const qc = useQueryClient();
  const [bankMask, setBankMask] = useState("");

  const { data } = useQuery({
    queryKey: ["driver-earnings"],
    queryFn: () =>
      apiFetch<{
        available_minor: number;
        pending_minor: number;
        currency: string;
        commissions: {
          ride_id: string;
          gross_amount_minor: number;
          commission_minor: number;
          net_driver_minor: number;
          currency: string;
        }[];
      }>("/api/v1/payments/driver/earnings"),
  });

  const { data: payouts } = useQuery({
    queryKey: ["driver-payouts"],
    queryFn: () =>
      apiFetch<{
        payout_destinations: { id: string; provider: string; account_mask: string; is_verified: boolean }[];
      }>("/api/v1/drivers/me/payout-destinations"),
  });

  const { data: stats } = useQuery({
    queryKey: ["driver-stats"],
    queryFn: () =>
      apiFetch<{ rating_avg: number; total_rides: number; acceptance_rate: number }>("/api/v1/drivers/me/stats"),
    retry: false,
  });

  const addPayout = useMutation({
    mutationFn: () =>
      apiFetch("/api/v1/drivers/me/payout-destinations", {
        method: "POST",
        body: JSON.stringify({ provider: "SHETAB_IBAN", account_mask: bankMask }),
      }),
    onSuccess: () => {
      setBankMask("");
      qc.invalidateQueries({ queryKey: ["driver-payouts"] });
      toast.success("Payout destination saved");
    },
    onError: (e: any) => toast.error(e?.message || "Failed to save payout"),
  });

  return (
    <MobileShell mode="driver" title="Driver Earnings">
      <div className="p-4 space-y-5">
        <div className="rounded-2xl border border-border bg-card p-5 space-y-1.5">
          <span className="text-xs text-muted-foreground">Available Earnings</span>
          <p className="text-3xl font-bold tracking-tight">
            {formatMoney(data?.available_minor ?? 0, data?.currency ?? "USD")}
          </p>
        </div>

        {stats && (
          <div className="grid grid-cols-3 gap-2">
            <div className="rounded-2xl border border-border bg-card p-3 text-center">
              <p className="text-[11px] text-muted-foreground">Rating</p>
              <p className="text-base font-bold mt-0.5">{stats.rating_avg.toFixed(1)} ★</p>
            </div>
            <div className="rounded-2xl border border-border bg-card p-3 text-center">
              <p className="text-[11px] text-muted-foreground">Trips</p>
              <p className="text-base font-bold mt-0.5">{stats.total_rides}</p>
            </div>
            <div className="rounded-2xl border border-border bg-card p-3 text-center">
              <p className="text-[11px] text-muted-foreground">Acceptance</p>
              <p className="text-base font-bold mt-0.5">{stats.acceptance_rate.toFixed(0)}%</p>
            </div>
          </div>
        )}

        <div className="rounded-2xl border border-border bg-card p-4 space-y-3">
          <p className="text-[11px] font-semibold uppercase tracking-wider text-muted-foreground flex items-center gap-1.5">
            <Landmark className="h-3.5 w-3.5" /> Payout Destinations
          </p>
          <div className="flex gap-2">
            <Input
              value={bankMask}
              onChange={setBankMask}
              placeholder="IR•• •••• •••• 4819"
              className="flex-1"
            />
            <Button onClick={() => addPayout.mutate()} disabled={!bankMask.trim()}>
              <Plus className="h-4 w-4" />
            </Button>
          </div>
          {(payouts?.payout_destinations ?? []).map((p) => (
            <div key={p.id} className="flex justify-between text-xs p-2.5 rounded-xl bg-secondary">
              <span className="font-medium">{p.provider}</span>
              <span className="font-mono text-muted-foreground">{p.account_mask}</span>
            </div>
          ))}
        </div>

        <div className="space-y-2">
          <h3 className="text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
            Completed Trip Settlements
          </h3>
          {(data?.commissions ?? []).length === 0 ? (
            <p className="text-xs text-muted-foreground text-center py-8">No completed trips yet.</p>
          ) : (
            (data?.commissions ?? []).map((c) => (
              <div key={c.ride_id} className="p-3.5 rounded-xl border border-border bg-card text-xs space-y-1">
                <div className="flex justify-between font-semibold">
                  <span>Net Driver Payout</span>
                  <span className="text-success">{formatMoney(c.net_driver_minor, c.currency)}</span>
                </div>
                <div className="flex justify-between text-muted-foreground">
                  <span>Gross: {formatMoney(c.gross_amount_minor, c.currency)}</span>
                  <span>Commission (15%): -{formatMoney(c.commission_minor, c.currency)}</span>
                </div>
              </div>
            ))
          )}
        </div>
      </div>
    </MobileShell>
  );
}
