import { useState, type ReactNode } from "react";
import { NavLink } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { Bell, Car, Clock, Home, User, Wallet } from "lucide-react";
import { BavooLogo } from "@/components/brand/BavooLogo";
import { BottomSheet } from "@/components/motion/bottom-sheet";
import { Button } from "@/components/motion/button";
import { apiFetch } from "@/services/api";

interface MobileShellProps {
  children: ReactNode;
  mode: "passenger" | "driver";
  title?: string;
  headerRight?: ReactNode;
  fullBleed?: boolean;
}

export function MobileShell({
  children,
  mode,
  title = "Bavoo Taxi",
  headerRight,
  fullBleed = false,
}: MobileShellProps) {
  const [notifOpen, setNotifOpen] = useState(false);

  const { data: notifData } = useQuery({
    queryKey: ["notifications-me"],
    queryFn: () =>
      apiFetch<{ notifications: { id: string; title: string; body: string; created_at: string }[] }>(
        "/api/v1/notifications/me"
      ),
    refetchInterval: 10000,
  });

  const navItems =
    mode === "passenger"
      ? [
          { to: "/passenger", label: "Ride", icon: Home, end: true },
          { to: "/passenger/wallet", label: "Wallet", icon: Wallet, end: false },
          { to: "/passenger/history", label: "History", icon: Clock, end: false },
          { to: "/passenger/profile", label: "Profile", icon: User, end: false },
        ]
      : [
          { to: "/driver", label: "Drive", icon: Car, end: true },
          { to: "/driver/earnings", label: "Earnings", icon: Wallet, end: false },
          { to: "/driver/profile", label: "Profile", icon: User, end: false },
        ];

  return (
    <div className="min-h-dvh w-full bg-[#0b0b0c] flex justify-center">
      <div className="relative flex flex-col w-full max-w-[430px] min-h-dvh bg-background text-foreground shadow-2xl border-x border-border overflow-x-hidden">
        <header className="sticky top-0 z-30 flex items-center justify-between px-4 h-14 glass-strong border-b border-border">
          <div className="flex items-center gap-2.5">
            <BavooLogo size={28} />
            <span className="font-semibold text-sm tracking-tight">{title}</span>
          </div>
          <div className="flex items-center gap-1.5">
            {headerRight}
            <Button
              size="icon"
              variant="ghost"
              onClick={() => setNotifOpen(true)}
              aria-label="Notifications"
              className="relative h-8 w-8"
            >
              <Bell className="h-4 w-4" />
              {(notifData?.notifications?.length ?? 0) > 0 && (
                <span className="absolute top-1.5 right-1.5 h-1.5 w-1.5 rounded-full bg-success" />
              )}
            </Button>
          </div>
        </header>

        <main className={`flex-1 flex flex-col ${fullBleed ? "pb-16 relative" : "pb-20"}`}>{children}</main>

        <nav className="fixed bottom-0 w-full max-w-[430px] z-30 glass-strong border-t border-border px-2 py-1.5 pb-[max(0.375rem,env(safe-area-inset-bottom))]">
          <div className="flex items-center justify-around">
            {navItems.map((item) => {
              const Icon = item.icon;
              return (
                <NavLink
                  key={item.to}
                  to={item.to}
                  end={item.end}
                  className={({ isActive }) =>
                    `flex flex-col items-center gap-0.5 px-3 py-1 rounded-xl text-[11px] font-medium transition-colors ${
                      isActive ? "text-primary" : "text-muted-foreground hover:text-foreground"
                    }`
                  }
                >
                  <Icon className="h-5 w-5" />
                  <span>{item.label}</span>
                </NavLink>
              );
            })}
          </div>
        </nav>
      </div>

      <BottomSheet
        open={notifOpen}
        onOpenChange={setNotifOpen}
        title="Notifications"
        description="Live ride and payment updates"
      >
        <div className="p-4 space-y-2.5">
          {(notifData?.notifications ?? []).length === 0 ? (
            <p className="text-xs text-muted-foreground text-center py-6">No notifications yet.</p>
          ) : (
            (notifData?.notifications ?? []).map((n) => (
              <div key={n.id} className="p-3 rounded-xl border border-border bg-card space-y-0.5">
                <p className="text-xs font-semibold">{n.title}</p>
                <p className="text-xs text-muted-foreground">{n.body}</p>
              </div>
            ))
          )}
        </div>
      </BottomSheet>
    </div>
  );
}
