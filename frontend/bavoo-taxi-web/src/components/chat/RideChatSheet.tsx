import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Send } from "lucide-react";
import { BottomSheet } from "@/components/motion/bottom-sheet";
import { Input } from "@/components/motion/input";
import { Button } from "@/components/motion/button";
import { apiFetch } from "@/services/api";

interface RideMessage {
  id: string;
  sender_role: string;
  body: string;
  created_at: string;
}

export function RideChatSheet({
  rideId,
  open,
  onOpenChange,
  selfRole,
}: {
  rideId: string;
  open: boolean;
  onOpenChange: (o: boolean) => void;
  selfRole: "passenger" | "driver";
}) {
  const qc = useQueryClient();
  const [text, setText] = useState("");

  const { data } = useQuery({
    queryKey: ["ride-messages", rideId],
    queryFn: () => apiFetch<{ messages: RideMessage[] }>(`/api/v1/rides/${rideId}/messages`),
    enabled: open && !!rideId,
    refetchInterval: open ? 2500 : false,
  });

  const send = useMutation({
    mutationFn: () =>
      apiFetch(`/api/v1/rides/${rideId}/messages`, {
        method: "POST",
        body: JSON.stringify({ body: text.trim() }),
      }),
    onSuccess: () => {
      setText("");
      qc.invalidateQueries({ queryKey: ["ride-messages", rideId] });
    },
  });

  return (
    <BottomSheet open={open} onOpenChange={onOpenChange} title="Ride Chat" description="Direct message during trip">
      <div className="p-4 flex flex-col gap-3">
        <div className="space-y-2 max-h-56 overflow-y-auto scrollbar-hide">
          {(data?.messages ?? []).length === 0 ? (
            <p className="text-xs text-muted-foreground text-center py-6">No messages yet. Say hello!</p>
          ) : (
            (data?.messages ?? []).map((m) => {
              const isMe = m.sender_role === selfRole;
              return (
                <div key={m.id} className={`flex ${isMe ? "justify-end" : "justify-start"}`}>
                  <div
                    className={`max-w-[78%] px-3 py-2 rounded-2xl text-xs ${
                      isMe ? "bg-primary text-primary-foreground" : "bg-secondary text-foreground"
                    }`}
                  >
                    <p>{m.body}</p>
                  </div>
                </div>
              );
            })
          )}
        </div>

        <div className="flex gap-2 pt-2 border-t border-border">
          <Input
            value={text}
            onChange={setText}
            placeholder="Message..."
            className="flex-1"
            onKeyDown={(e) => {
              if (e.key === "Enter" && text.trim()) send.mutate();
            }}
          />
          <Button size="icon" onClick={() => send.mutate()} disabled={!text.trim() || send.isPending}>
            <Send className="h-4 w-4" />
          </Button>
        </div>
      </div>
    </BottomSheet>
  );
}
