import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "react-router-dom";
import { MapPin, Power, CheckCircle2, X } from "lucide-react";
import { MobileShell } from "@/layouts/MobileShell";
import { SlideActionButton } from "@/components/motion/slide-action-button";
import { StatefulButton } from "@/components/motion/button/stateful";
import { toast } from "@/components/motion/animated-toast-stack";
import { apiFetch, formatMoney, setTokens } from "@/services/api";
import { useAuth } from "@/stores/authStore";

interface DriverProfile {
  id: string;
  full_name: string;
  onboarding_status: string;
  availability_status: string;
  vehicle?: {
    service_type_code: string;
    make: string;
    model: string;
    plate_number: string;
  };
}

interface Offer {
  id: string;
  ride_id: string;
  estimated_fare_minor: number;
  currency: string;
  pickup_address: string;
  dropoff_address: string;
}

interface Ride {
  id: string;
  status: string;
  pickup_address: string;
  dropoff_address: string;
  quoted_amount_minor: number;
  currency: string;
}

export function DriverHomePage() {
  const { user, refreshMe } = useAuth();
  const qc = useQueryClient();
  const [fullName, setFullName] = useState("Alex Mercer");
  const [plate, setPlate] = useState("BAV-402");
  const isDriverRole = user?.roles.includes("driver") ?? false;

  const { data: driver, isLoading } = useQuery({
    queryKey: ["driver-me"],
    queryFn: () => apiFetch<DriverProfile>("/api/v1/drivers/me"),
    enabled: isDriverRole,
    retry: false,
  });

  const isOnline = driver?.availability_status === "ONLINE_AVAILABLE";

  const { data: offersData } = useQuery({
    queryKey: ["driver-offers"],
    queryFn: () => apiFetch<{ offers: Offer[] }>("/api/v1/dispatch/offers/me"),
    enabled: isDriverRole && isOnline,
    refetchInterval: 3000,
  });

  const { data: ridesData } = useQuery({
    queryKey: ["driver-rides"],
    queryFn: () => apiFetch<{ rides: Ride[] }>("/api/v1/rides"),
    enabled: isDriverRole,
    refetchInterval: 3000,
  });

  const activeRide = (ridesData?.rides ?? []).find((r) =>
    ["DRIVER_ASSIGNED", "DRIVER_ARRIVING", "DRIVER_ARRIVED", "IN_PROGRESS"].includes(r.status)
  );

  // Send live GPS ping every 5s when online
  useEffect(() => {
    if (!isDriverRole || !isOnline) return;
    const ping = () => {
      apiFetch("/api/v1/locations/drivers/me/location", {
        method: "POST",
        body: JSON.stringify({
          latitude: 37.7897,
          longitude: -122.4014,
          heading: 90,
          service_type_code: driver?.vehicle?.service_type_code ?? "standard",
        }),
      }).catch(() => {});
    };
    ping();
    const t = setInterval(ping, 5000);
    return () => clearInterval(t);
  }, [isDriverRole, isOnline, driver?.vehicle?.service_type_code]);

  const enrollAndApply = useMutation({
    mutationFn: async () => {
      const enroll = await apiFetch<{ access_token: string }>("/api/v1/identity/driver-role/enroll", {
        method: "POST",
      });
      setTokens(enroll.access_token, localStorage.getItem("bavoo_refresh_token") || "");
      await refreshMe();
      await apiFetch("/api/v1/drivers/applications", {
        method: "POST",
        body: JSON.stringify({
          full_name: fullName,
          phone_e164: user?.phone_e164 ?? "",
          service_type_code: "standard",
          make: "Toyota",
          model: "Camry",
          model_year: 2024,
          color: "Pearl White",
          plate_number: plate,
        }),
      });
    },
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["driver-me"] });
      toast.success("Driver application submitted");
    },
    onError: (e: any) => toast.error(e?.message || "Application failed"),
  });

  const toggleAvail = useMutation({
    mutationFn: (next: string) =>
      apiFetch("/api/v1/drivers/me/availability", {
        method: "POST",
        body: JSON.stringify({ availability_status: next }),
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["driver-me"] });
    },
    onError: (e: any) => toast.error(e?.message || "Cannot change availability"),
  });

  const acceptOffer = useMutation({
    mutationFn: (offerId: string) =>
      apiFetch(`/api/v1/dispatch/offers/${offerId}/accept`, { method: "POST" }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["driver-offers"] });
      qc.invalidateQueries({ queryKey: ["driver-rides"] });
      toast.success("Ride accepted!");
    },
    onError: (e: any) => toast.error(e?.message || "Could not accept offer"),
  });

  const rejectOffer = useMutation({
    mutationFn: (offerId: string) =>
      apiFetch(`/api/v1/dispatch/offers/${offerId}/reject`, { method: "POST" }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["driver-offers"] }),
  });

  const transitionRide = useMutation({
    mutationFn: ({ rideId, status }: { rideId: string; status: string }) =>
      apiFetch(`/api/v1/rides/${rideId}/status`, {
        method: "POST",
        body: JSON.stringify({ status }),
      }),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({ queryKey: ["driver-rides"] });
      toast.success(`Ride updated: ${vars.status.replaceAll("_", " ")}`);
    },
    onError: (e: any) => toast.error(e?.message || "Transition failed"),
  });

  const nextStep = (status: string): { next: string; label: string } | null => {
    switch (status) {
      case "DRIVER_ASSIGNED":
        return { next: "DRIVER_ARRIVED", label: "Slide when Arrived at Pickup" };
      case "DRIVER_ARRIVING":
        return { next: "DRIVER_ARRIVED", label: "Slide when Arrived at Pickup" };
      case "DRIVER_ARRIVED":
        return { next: "IN_PROGRESS", label: "Slide to Start Ride" };
      case "IN_PROGRESS":
        return { next: "COMPLETED", label: "Slide to Complete Ride" };
      default:
        return null;
    }
  };

  return (
    <MobileShell
      mode="driver"
      title="Bavoo Driver"
      headerRight={
        <Link to="/passenger" className="text-xs font-medium text-muted-foreground hover:text-foreground">
          Passenger
        </Link>
      }
    >
      <div className="p-4 space-y-4">
        {!isDriverRole || (!isLoading && !driver) ? (
          <div className="rounded-2xl border border-border bg-card p-4 space-y-3">
            <h2 className="font-semibold text-base">Become a Bavoo Driver</h2>
            <p className="text-xs text-muted-foreground">
              Submit your driver profile and vehicle details for onboarding verification.
            </p>
            <input
              value={fullName}
              onChange={(e) => setFullName(e.target.value)}
              placeholder="Full Name"
              className="w-full px-3 py-2.5 rounded-xl border border-border bg-background text-sm"
            />
            <input
              value={plate}
              onChange={(e) => setPlate(e.target.value)}
              placeholder="Vehicle Plate Number"
              className="w-full px-3 py-2.5 rounded-xl border border-border bg-background text-sm"
            />
            <StatefulButton
              className="w-full h-11 rounded-xl"
              state={enrollAndApply.isPending ? "loading" : "idle"}
              onClick={() => enrollAndApply.mutate()}
            >
              Submit Driver Application
            </StatefulButton>
          </div>
        ) : driver ? (
          <>
            {/* Driver Status & Availability */}
            <div className="rounded-2xl border border-border bg-card p-4 space-y-3">
              <div className="flex items-center justify-between">
                <div>
                  <p className="font-semibold text-base">{driver.full_name}</p>
                  <p className="text-xs text-muted-foreground">
                    {driver.vehicle
                      ? `${driver.vehicle.make} ${driver.vehicle.model} • ${driver.vehicle.plate_number}`
                      : "No vehicle"}
                  </p>
                </div>
                <span
                  className={`text-[11px] font-semibold px-2.5 py-1 rounded-full ${
                    driver.onboarding_status === "APPROVED"
                      ? "bg-emerald-500/10 text-emerald-700"
                      : "bg-amber-500/10 text-amber-700"
                  }`}
                >
                  {driver.onboarding_status}
                </span>
              </div>

              {driver.onboarding_status === "APPROVED" ? (
                <button
                  type="button"
                  onClick={() => toggleAvail.mutate(isOnline ? "OFFLINE" : "ONLINE_AVAILABLE")}
                  className={`w-full h-12 rounded-xl font-semibold text-sm flex items-center justify-center gap-2 transition-colors ${
                    isOnline
                      ? "bg-emerald-600 text-white"
                      : "bg-foreground text-background"
                  }`}
                >
                  <Power className="h-4 w-4" />
                  {isOnline ? "Online & Available (Tap to go Offline)" : "Go Online"}
                </button>
              ) : (
                <p className="text-xs text-amber-700 bg-amber-500/10 p-3 rounded-xl">
                  Your application is {driver.onboarding_status}. An onboarding agent must approve your profile in{" "}
                  <Link to="/operations" className="underline font-semibold">
                    Operations
                  </Link>{" "}
                  before you can go online.
                </p>
              )}
            </div>

            {/* Active Ride Workflow */}
            {activeRide && (
              <div className="rounded-2xl border-2 border-foreground bg-card p-4 space-y-4">
                <div className="flex items-center justify-between">
                  <span className="text-xs font-bold uppercase tracking-wider text-emerald-600 flex items-center gap-1">
                    <CheckCircle2 className="h-4 w-4" /> Active Trip: {activeRide.status.replaceAll("_", " ")}
                  </span>
                  <span className="font-bold text-sm">
                    {formatMoney(activeRide.quoted_amount_minor, activeRide.currency)}
                  </span>
                </div>
                <div className="text-xs space-y-1">
                  <p className="flex items-center gap-1.5 font-medium">
                    <MapPin className="h-3.5 w-3.5 text-emerald-600" /> {activeRide.pickup_address}
                  </p>
                  <p className="flex items-center gap-1.5 text-muted-foreground">
                    <MapPin className="h-3.5 w-3.5 text-rose-600" /> {activeRide.dropoff_address}
                  </p>
                </div>
                {(() => {
                  const step = nextStep(activeRide.status);
                  if (!step) return null;
                  return (
                    <SlideActionButton
                      className="w-full"
                      completeLabel="Confirmed"
                      onComplete={() => transitionRide.mutate({ rideId: activeRide.id, status: step.next })}
                    >
                      {step.label}
                    </SlideActionButton>
                  );
                })()}
              </div>
            )}

            {/* Incoming Ride Offers */}
            {!activeRide && isOnline && (
              <div className="space-y-3">
                <h3 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                  Incoming Ride Offers ({offersData?.offers.length ?? 0})
                </h3>
                {(offersData?.offers ?? []).length === 0 ? (
                  <p className="text-xs text-muted-foreground text-center py-8 border border-dashed border-border rounded-2xl">
                    Waiting for nearby ride requests...
                  </p>
                ) : (
                  (offersData?.offers ?? []).map((offer) => (
                    <div key={offer.id} className="rounded-2xl border border-border bg-card p-4 space-y-3">
                      <div className="flex items-center justify-between">
                        <span className="text-xs font-semibold px-2 py-0.5 rounded-full bg-emerald-500/10 text-emerald-700">
                          New Offer
                        </span>
                        <span className="text-lg font-bold">
                          {formatMoney(offer.estimated_fare_minor, offer.currency)}
                        </span>
                      </div>
                      <div className="text-xs space-y-1">
                        <p className="font-medium truncate">Pickup: {offer.pickup_address}</p>
                        <p className="text-muted-foreground truncate">Dropoff: {offer.dropoff_address}</p>
                      </div>
                      <SlideActionButton
                        className="w-full"
                        completeLabel="Accepted!"
                        onComplete={() => acceptOffer.mutate(offer.id)}
                      >
                        Slide to Accept Offer
                      </SlideActionButton>
                      <button
                        type="button"
                        onClick={() => rejectOffer.mutate(offer.id)}
                        className="w-full py-2 text-xs text-muted-foreground hover:text-foreground flex items-center justify-center gap-1"
                      >
                        <X className="h-3.5 w-3.5" /> Decline
                      </button>
                    </div>
                  ))
                )}
              </div>
            )}
          </>
        ) : null}
      </div>
    </MobileShell>
  );
}
