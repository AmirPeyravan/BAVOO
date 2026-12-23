import { createContext, useContext } from "react";

export interface AuthUser {
  account_id: string;
  phone_e164: string;
  roles: string[];
  permissions: string[];
}

export interface AuthContextValue {
  user: AuthUser | null;
  isLoading: boolean;
  setUser: (u: AuthUser | null) => void;
  refreshMe: () => Promise<void>;
  logout: () => void;
}

export const AuthContext = createContext<AuthContextValue | null>(null);

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used inside AuthProvider");
  return ctx;
}
