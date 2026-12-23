import { useState } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { Clock, MessageSquareWarning } from "lucide-react";
import { MobileShell } from "@/layouts/MobileShell";
import { Button } from "@/components/motion/button";
import { BottomSheet } from "@/components/motion/bottom-sheet";
import { Input } from "@/components/motion/input";
import { StatefulButton } from "@/components/motion/button/stateful";
import { toast } from "@/components/motion/animated-toast-stack";
import { apiFetch, formatMoney } from "@/services/api";

export function PassengerHistoryPage() {
  const [complaintRideId, setComplaintRideId] = useState<string | null>(null);
  const [subject, setSubject] = useState("Fare or route issue");
  const [body, setBody] = useState("");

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

  const submitTicket = useMutation({
    mutationFn: () =>
      apiFetch("/api/v1/operations/tickets", {
        method: "POST",
        body: JSON.stringify({
          ride_id: complaintRideId,
          category: "ride_complaint",
          subject,
          body: body || "Passenger requested support review",
        }),
      }),
    onSuccess: () => {
      setComplaintRideId(null);
      setBody("");
      toast.success("Support ticket submitted");
    },
    onError: (e: any) => toast.error(e?.message || "Failed to submit ticket"),
  });

  return (
    <MobileShell mode="passenger" title="Ride History">
      <div className="p-4 space-y-3">
        {isLoading ? (
          <p className="text-xs text-muted-foreground text-center py-8">Loading rides...</p>
        ) : (data?.rides ?? []).length === 0 ? (
          <div className="text-center py-12 space-y-2 rounded-2xl border border-dashed border-border">
            <Clock className="h-8 w-8 mx-auto text-muted-foreground/50" />
            <p className="text-sm font-medium">No rides yet</p>
            <p className="text-xs text-muted-foreground">Your completed and active rides will appear here.</p>
          </div>
        ) : (
          (data?.rides ?? []).map((r) => (
            <div key={r.id} className="p-4 rounded-2xl border border-border bg-card space-y-2.5">
              <div className="flex items-center justify-between">
                <span className="text-[11px] font-semibold px-2.5 py-0.5 rounded-full bg-secondary">
                  {r.status}
                </span>
                <span className="text-sm font-bold">{formatMoney(r.final_amount_minor, r.currency)}</span>
              </div>
              <div className="text-xs space-y-0.5">
                <p className="truncate font-medium">{r.pickup_address}</p>
                <p className="truncate text-muted-foreground">→ {r.dropoff_address}</p>
              </div>
              <div className="flex items-center justify-between pt-1 border-t border-border text-[11px] text-muted-foreground">
                <span>{new Date(r.requested_at).toLocaleString()}</span>
                <Button
                  size="sm"
                  variant="ghost"
                  className="h-7 px-2 text-[11px]"
                  onClick={() => setComplaintRideId(r.id)}
                >
                  <MessageSquareWarning className="h-3.5 w-3.5 mr-1" /> Help
                </Button>
              </div>
            </div>
          ))
        )}
      </div>

      <BottomSheet
        open={!!complaintRideId}
        onOpenChange={(o) => !o && setComplaintRideId(null)}
        title="Report Ride Issue"
        description="Send a complaint to Bavoo Support"
      >
        <div className="p-4 space-y-3">
          <Input label="Subject" value={subject} onChange={setSubject} />
          <Input label="Details" value={body} onChange={setBody} placeholder="Describe what happened..." />
          <StatefulButton
            className="w-full h-11 rounded-xl"
            state={submitTicket.isPending ? "loading" : "idle"}
            onClick={() => submitTicket.mutate()}
          >
            Submit Support Ticket
          </StatefulButton>
        </div>
      </BottomSheet>
    </MobileShell>
  );
}
