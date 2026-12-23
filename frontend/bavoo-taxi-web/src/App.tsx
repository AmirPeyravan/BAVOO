import { useCallback, useEffect, useState, type ReactNode } from "react";
import { BrowserRouter, Navigate, Route, Routes } from "react-router-dom";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { MotionConfig } from "motion/react";
import { AnimatedToastStack, useAnimatedToastStack } from "@/components/motion/animated-toast-stack";
import { apiFetch, clearTokens, getAccessToken } from "@/services/api";
import { AuthContext, type AuthUser } from "@/stores/authStore";
import { LoginPage } from "@/features/auth/LoginPage";
import { PassengerRidePage } from "@/features/passenger/PassengerRidePage";
import { PassengerWalletPage } from "@/features/passenger/PassengerWalletPage";
import { PassengerHistoryPage } from "@/features/passenger/PassengerHistoryPage";
import { PassengerProfilePage } from "@/features/passenger/PassengerProfilePage";
import { DriverHomePage } from "@/features/driver/DriverHomePage";
import { DriverEarningsPage } from "@/features/driver/DriverEarningsPage";
import { OperationsDashboardPage } from "@/features/operations/OperationsDashboardPage";

const queryClient = new QueryClient();

function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<AuthUser | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  const refreshMe = useCallback(async () => {
    const token = getAccessToken();
    if (!token) {
      setUser(null);
      setIsLoading(false);
      return;
    }
    try {
      const me = await apiFetch<AuthUser>("/api/v1/identity/me");
      setUser(me);
    } catch {
      clearTokens();
      setUser(null);
    } finally {
      setIsLoading(false);
    }
  }, []);

  useEffect(() => {
    refreshMe();
  }, [refreshMe]);

  const logout = () => {
    clearTokens();
    setUser(null);
  };

  return (
    <AuthContext.Provider value={{ user, isLoading, setUser, refreshMe, logout }}>
      {children}
    </AuthContext.Provider>
  );
}

function RequireAuth({ children }: { children: ReactNode }) {
  const [hasToken] = useState(() => !!getAccessToken());
  if (!hasToken && !getAccessToken()) {
    return <Navigate to="/login" replace />;
  }
  return <>{children}</>;
}

function ToastPortal() {
  const { toasts, dismissToast } = useAnimatedToastStack();
  return <AnimatedToastStack toasts={toasts} onDismiss={dismissToast} position="top-center" fixed />;
}

export function App() {
  return (
    <MotionConfig reducedMotion="user">
      <QueryClientProvider client={queryClient}>
        <AuthProvider>
          <BrowserRouter>
            <ToastPortal />
            <Routes>
              <Route path="/login" element={<LoginPage />} />
              <Route
                path="/passenger"
                element={
                  <RequireAuth>
                    <PassengerRidePage />
                  </RequireAuth>
                }
              />
              <Route
                path="/passenger/wallet"
                element={
                  <RequireAuth>
                    <PassengerWalletPage />
                  </RequireAuth>
                }
              />
              <Route
                path="/passenger/history"
                element={
                  <RequireAuth>
                    <PassengerHistoryPage />
                  </RequireAuth>
                }
              />
              <Route
                path="/passenger/profile"
                element={
                  <RequireAuth>
                    <PassengerProfilePage />
                  </RequireAuth>
                }
              />
              <Route
                path="/driver"
                element={
                  <RequireAuth>
                    <DriverHomePage />
                  </RequireAuth>
                }
              />
              <Route
                path="/driver/earnings"
                element={
                  <RequireAuth>
                    <DriverEarningsPage />
                  </RequireAuth>
                }
              />
              <Route
                path="/driver/profile"
                element={
                  <RequireAuth>
                    <PassengerProfilePage />
                  </RequireAuth>
                }
              />
              <Route
                path="/operations"
                element={
                  <RequireAuth>
                    <OperationsDashboardPage />
                  </RequireAuth>
                }
              />
              <Route path="*" element={<Navigate to="/passenger" replace />} />
            </Routes>
          </BrowserRouter>
        </AuthProvider>
      </QueryClientProvider>
    </MotionConfig>
  );
}

export default App;
