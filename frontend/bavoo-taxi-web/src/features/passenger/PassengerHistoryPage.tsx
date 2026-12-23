import { useQuery } from "@tanstack/react-query";
import { Clock } from "lucide-react";
import { MobileShell } from "@/layouts/MobileShell";
import { apiFetch, formatMoney } from "@/services/api";

export function PassengerHistoryPage() {
  const { data, isLoading } = useQuery({
    queryKey: ["rides-history"],
    queryFn: () =>
      apiFetch<{
        rides: {
          id: string;
          status: string;
          payment_status: string;
          final_amount_minor: number;
          currency: string;
          pickup_address: string;
          dropoff_address: string;
          requested_at: string;
        }[];
      }>("/api/v1/rides"),
  });

  return (
    <MobileShell mode="passenger" title="Ride History">
      <div className="p-4 space-y-3">
        {isLoading ? (
          <p className="text-xs text-muted-foreground text-center py-8">Loading rides...</p>
        ) : (data?.rides ?? []).length === 0 ? (
          <div className="text-center py-12 space-y-2">
            <Clock className="h-8 w-8 mx-auto text-muted-foreground/50" />
            <p className="text-sm font-medium">No rides yet</p>
            <p className="text-xs text-muted-foreground">Your completed and active rides will appear here.</p>
          </div>
        ) : (
          (data?.rides ?? []).map((r) => (
            <div key={r.id} className="p-3.5 rounded-2xl border border-border bg-card space-y-2">
              <div className="flex items-center justify-between">
                <span className="text-[11px] font-semibold px-2 py-0.5 rounded-full bg-foreground/5">
                  {r.status}
                </span>
                <span className="text-sm font-bold">{formatMoney(r.final_amount_minor, r.currency)}</span>
              </div>
              <div className="text-xs space-y-0.5">
                <p className="truncate font-medium">{r.pickup_address}</p>
                <p className="truncate text-muted-foreground">→ {r.dropoff_address}</p>
              </div>
              <div className="flex justify-between text-[11px] text-muted-foreground">
                <span>{new Date(r.requested_at).toLocaleString()}</span>
                <span>Payment: {r.payment_status}</span>
              </div>
            </div>
          ))
        )}
      </div>
    </MobileShell>
  );
}
