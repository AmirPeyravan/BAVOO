import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "react-router-dom";
import { MapPin, CheckCircle2, X, MessageCircle } from "lucide-react";
import { MobileShell } from "@/layouts/MobileShell";
import { IranMap } from "@/components/map/IranMap";
import { RideChatSheet } from "@/components/chat/RideChatSheet";
import { SlideActionButton } from "@/components/motion/slide-action-button";
import { StatefulButton } from "@/components/motion/button/stateful";
import { Button } from "@/components/motion/button";
import { Input } from "@/components/motion/input";
import { Switch } from "@/components/motion/switch";
import { Loader } from "@/components/motion/loader";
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
  pickup_lat: number;
  pickup_lng: number;
  dropoff_lat: number;
  dropoff_lng: number;
}

interface Ride {
  id: string;
  status: string;
  pickup_address: string;
  dropoff_address: string;
  pickup_lat: number;
  pickup_lng: number;
  dropoff_lat: number;
  dropoff_lng: number;
  quoted_amount_minor: number;
  currency: string;
}

export function DriverHomePage() {
  const { user, refreshMe } = useAuth();
  const qc = useQueryClient();
  const [fullName, setFullName] = useState("Alex Mercer");
  const [plate, setPlate] = useState("BAV-402");
  const [chatOpen, setChatOpen] = useState(false);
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
  const firstOffer = offersData?.offers?.[0];

  useEffect(() => {
    if (!isDriverRole || !isOnline) return;
    const ping = () => {
      apiFetch("/api/v1/locations/drivers/me/location", {
        method: "POST",
        body: JSON.stringify({
          latitude: 35.7025,
          longitude: 51.3495,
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

  const mapPickup = activeRide
    ? { lat: activeRide.pickup_lat, lng: activeRide.pickup_lng }
    : firstOffer
      ? { lat: firstOffer.pickup_lat, lng: firstOffer.pickup_lng }
      : { lat: 35.7025, lng: 51.3495 };

  const mapDropoff = activeRide
    ? { lat: activeRide.dropoff_lat, lng: activeRide.dropoff_lng }
    : firstOffer
      ? { lat: firstOffer.dropoff_lat, lng: firstOffer.dropoff_lng }
      : { lat: 35.6901, lng: 51.3142 };

  return (
    <MobileShell
      mode="driver"
      title="Bavoo Driver"
      fullBleed
      headerRight={
        <Link to="/passenger" className="text-xs font-medium text-muted-foreground hover:text-foreground">
          Passenger
        </Link>
      }
    >
      <div className="relative flex-1 min-h-[calc(100dvh-7.5rem)] w-full overflow-hidden">
        <IranMap
          pickup={mapPickup}
          dropoff={mapDropoff}
          driver={{ lat: 35.7025, lng: 51.3495 }}
        />

        {driver && driver.onboarding_status === "APPROVED" && (
          <div className="absolute top-3 left-3 right-3 z-[400] flex items-center justify-between px-3.5 py-2 rounded-2xl glass-strong border border-border">
            <div>
              <p className="text-xs font-semibold">{isOnline ? "Online • Tehran" : "Offline"}</p>
              <p className="text-[10px] text-muted-foreground">
                {driver.vehicle ? `${driver.vehicle.make} ${driver.vehicle.model} • ${driver.vehicle.plate_number}` : ""}
              </p>
            </div>
            <Switch
              checked={isOnline}
              onCheckedChange={(checked) => toggleAvail.mutate(checked ? "ONLINE_AVAILABLE" : "OFFLINE")}
            />
          </div>
        )}

        <div className="absolute inset-x-3 bottom-3 z-[400] rounded-3xl glass-strong border border-border p-4 shadow-2xl space-y-3">
          {!isDriverRole || (!isLoading && !driver) ? (
            <div className="space-y-3">
              <h2 className="font-semibold text-base">Become a Bavoo Driver</h2>
              <Input label="Full Name" value={fullName} onChange={setFullName} placeholder="Alex Mercer" />
              <Input label="Vehicle Plate Number" value={plate} onChange={setPlate} placeholder="BAV-402" />
              <StatefulButton
                className="w-full h-11 rounded-xl"
                state={enrollAndApply.isPending ? "loading" : "idle"}
                onClick={() => enrollAndApply.mutate()}
              >
                Submit Driver Application
              </StatefulButton>
            </div>
          ) : driver ? (
            driver.onboarding_status !== "APPROVED" ? (
              <p className="text-xs text-warning bg-warning/10 p-3 rounded-xl">
                Application status: <strong>{driver.onboarding_status}</strong>. Approve it in{" "}
                <Link to="/operations" className="underline font-semibold">
                  Operations
                </Link>{" "}
                to go online.
              </p>
            ) : activeRide ? (
              <div className="space-y-3">
                <div className="flex items-center justify-between">
                  <span className="text-xs font-bold uppercase tracking-wider text-success flex items-center gap-1">
                    <CheckCircle2 className="h-4 w-4" /> {activeRide.status.replaceAll("_", " ")}
                  </span>
                  <span className="font-bold text-sm">
                    {formatMoney(activeRide.quoted_amount_minor, activeRide.currency)}
                  </span>
                </div>
                <div className="text-xs space-y-1">
                  <p className="flex items-center gap-1.5 font-medium truncate">
                    <MapPin className="h-3.5 w-3.5 text-success shrink-0" /> {activeRide.pickup_address}
                  </p>
                  <p className="flex items-center gap-1.5 text-muted-foreground truncate">
                    <MapPin className="h-3.5 w-3.5 text-accent shrink-0" /> {activeRide.dropoff_address}
                  </p>
                </div>
                {(() => {
                  const step = nextStep(activeRide.status);
                  if (!step) return null;
                  return (
                    <div className="space-y-2">
                      <SlideActionButton
                        className="w-full"
                        completeLabel="Confirmed"
                        onComplete={() => transitionRide.mutate({ rideId: activeRide.id, status: step.next })}
                      >
                        {step.label}
                      </SlideActionButton>
                      <Button variant="secondary" className="w-full h-9 rounded-xl text-xs" onClick={() => setChatOpen(true)}>
                        <MessageCircle className="h-3.5 w-3.5 mr-1.5" /> Message Passenger
                      </Button>
                    </div>
                  );
                })()}
              </div>
            ) : !isOnline ? (
              <p className="text-xs text-muted-foreground text-center py-2">
                You are offline. Toggle the switch above to start receiving rides.
              </p>
            ) : firstOffer ? (
              <div className="space-y-3">
                <div className="flex items-center justify-between">
                  <span className="text-xs font-semibold px-2.5 py-0.5 rounded-full bg-success/15 text-success">
                    New Ride Request
                  </span>
                  <span className="text-lg font-bold">
                    {formatMoney(firstOffer.estimated_fare_minor, firstOffer.currency)}
                  </span>
                </div>
                <div className="text-xs space-y-1">
                  <p className="font-medium truncate">Pickup: {firstOffer.pickup_address}</p>
                  <p className="text-muted-foreground truncate">Dropoff: {firstOffer.dropoff_address}</p>
                </div>
                <SlideActionButton
                  className="w-full"
                  completeLabel="Accepted!"
                  onComplete={() => acceptOffer.mutate(firstOffer.id)}
                >
                  Slide to Accept Offer
                </SlideActionButton>
                <button
                  type="button"
                  onClick={() => rejectOffer.mutate(firstOffer.id)}
                  className="w-full py-1 text-xs text-muted-foreground hover:text-foreground flex items-center justify-center gap-1"
                >
                  <X className="h-3.5 w-3.5" /> Decline
                </button>
              </div>
            ) : (
              <div className="flex items-center gap-3 py-1">
                <Loader variant="dots" size={20} />
                <p className="text-xs text-muted-foreground">Online — scanning for nearby Tehran requests...</p>
              </div>
            )
          ) : null}
        </div>
      </div>

      {activeRide && (
        <RideChatSheet rideId={activeRide.id} open={chatOpen} onOpenChange={setChatOpen} selfRole="driver" />
      )}
    </MobileShell>
  );
}
