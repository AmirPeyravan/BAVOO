import type { ReactNode } from "react";
import { NavLink } from "react-router-dom";
import { Car, Clock, Home, User, Wallet } from "lucide-react";

interface MobileShellProps {
  children: ReactNode;
  mode: "passenger" | "driver";
  title?: string;
  headerRight?: ReactNode;
}

export function MobileShell({ children, mode, title = "Bavoo Taxi", headerRight }: MobileShellProps) {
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
    <div className="min-h-dvh w-full bg-neutral-100 flex justify-center">
      {/* Mobile-first 390x844 reference frame, max 430px centered on desktop */}
      <div className="relative flex flex-col w-full max-w-[430px] min-h-dvh bg-background text-foreground shadow-xl border-x border-border overflow-x-hidden">
        <header className="sticky top-0 z-20 flex items-center justify-between px-4 h-14 bg-background/90 backdrop-blur-md border-b border-border">
          <div className="flex items-center gap-2">
            <span className="inline-flex h-7 w-7 items-center justify-center rounded-lg bg-foreground text-background text-xs font-bold tracking-tight">
              B
            </span>
            <span className="font-semibold text-sm tracking-tight">{title}</span>
          </div>
          {headerRight}
        </header>

        <main className="flex-1 flex flex-col pb-20">{children}</main>

        <nav className="fixed bottom-0 w-full max-w-[430px] z-20 bg-background/95 backdrop-blur-md border-t border-border px-2 py-1.5 pb-[max(0.375rem,env(safe-area-inset-bottom))]">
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
                      isActive ? "text-foreground" : "text-muted-foreground hover:text-foreground"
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
    </div>
  );
}
