import { useQuery } from "@tanstack/react-query";
import { MobileShell } from "@/layouts/MobileShell";
import { apiFetch, formatMoney } from "@/services/api";

export function DriverEarningsPage() {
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

  return (
    <MobileShell mode="driver" title="Driver Earnings">
      <div className="p-4 space-y-4">
        <div className="rounded-2xl bg-neutral-900 text-white p-5 space-y-2">
          <span className="text-xs text-neutral-400">Available Earnings</span>
          <p className="text-3xl font-bold">{formatMoney(data?.available_minor ?? 0, data?.currency ?? "USD")}</p>
        </div>

        <div className="space-y-2">
          <h3 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
            Completed Trip Settlements
          </h3>
          {(data?.commissions ?? []).length === 0 ? (
            <p className="text-xs text-muted-foreground text-center py-8">No completed trips yet.</p>
          ) : (
            (data?.commissions ?? []).map((c) => (
              <div key={c.ride_id} className="p-3.5 rounded-xl border border-border bg-card text-xs space-y-1">
                <div className="flex justify-between font-semibold">
                  <span>Net Driver Payout</span>
                  <span className="text-emerald-600">{formatMoney(c.net_driver_minor, c.currency)}</span>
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
