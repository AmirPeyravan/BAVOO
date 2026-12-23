import { Link } from "react-router-dom";
import { Car, LogOut, Shield } from "lucide-react";
import { MobileShell } from "@/layouts/MobileShell";
import { useAuth } from "@/stores/authStore";

export function PassengerProfilePage() {
  const { user, logout } = useAuth();

  return (
    <MobileShell mode="passenger" title="Profile">
      <div className="p-4 space-y-4">
        <div className="p-4 rounded-2xl border border-border bg-card space-y-1">
          <p className="font-semibold text-base">{user?.phone_e164}</p>
          <p className="text-xs text-muted-foreground">Account ID: {user?.account_id}</p>
          <div className="flex flex-wrap gap-1.5 pt-2">
            {(user?.roles ?? []).map((r) => (
              <span key={r} className="text-[11px] px-2 py-0.5 rounded-full bg-foreground/5 font-medium">
                {r}
              </span>
            ))}
          </div>
        </div>

        <div className="space-y-2">
          <Link
            to="/driver"
            className="flex items-center justify-between p-3.5 rounded-2xl border border-border bg-card text-sm font-medium hover:bg-neutral-50"
          >
            <span className="flex items-center gap-2.5">
              <Car className="h-4 w-4" /> Switch to Driver Mode
            </span>
            <span className="text-xs text-muted-foreground">→</span>
          </Link>

          <Link
            to="/operations"
            className="flex items-center justify-between p-3.5 rounded-2xl border border-border bg-card text-sm font-medium hover:bg-neutral-50"
          >
            <span className="flex items-center gap-2.5">
              <Shield className="h-4 w-4" /> Operations Workspace
            </span>
            <span className="text-xs text-muted-foreground">→</span>
          </Link>

          <button
            type="button"
            onClick={logout}
            className="w-full flex items-center gap-2.5 p-3.5 rounded-2xl border border-rose-500/20 text-rose-600 text-sm font-medium"
          >
            <LogOut className="h-4 w-4" /> Sign Out
          </button>
        </div>
      </div>
    </MobileShell>
  );
}
