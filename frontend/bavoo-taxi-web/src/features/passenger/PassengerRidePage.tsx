import { useState } from "react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { MapPin, Navigation, Car, Star, CreditCard, Receipt, XCircle } from "lucide-react";
import { MobileShell } from "@/layouts/MobileShell";
import { StatefulButton, type ButtonState } from "@/components/motion/button/stateful";
import { Loader } from "@/components/motion/loader";
import { BottomSheet } from "@/components/motion/bottom-sheet";
import { toast } from "@/components/motion/animated-toast-stack";
import { apiFetch, formatMoney } from "@/services/api";

interface ServiceType {
  code: string;
  display_name: string;
  description: string;
  max_passengers: number;
  currency: string;
  base_fare_minor: number;
  minimum_fare_minor: number;
}

interface FareQuote {
  id: string;
  service_type_code: string;
  distance_meters: number;
  duration_seconds: number;
  total_amount_minor: number;
  currency: string;
  items: { item_code: string; label: string; amount_minor: number }[];
}

interface Ride {
  id: string;
  status: string;
  payment_status: string;
  payment_method: string;
  driver_account_id?: string;
  service_type_code: string;
  quoted_amount_minor: number;
  final_amount_minor: number;
  currency: string;
  pickup_address: string;
  dropoff_address: string;
}

interface DriverInfo {
  full_name: string;
  rating_avg: number;
  vehicle?: {
    make: string;
    model: string;
    color: string;
    plate_number: string;
  };
}

export function PassengerRidePage() {
  const qc = useQueryClient();
  const [pickupAddress, setPickupAddress] = useState("Downtown Transit Hub - North Plaza");
  const [pickupCoords, setPickupCoords] = useState({ lat: 37.79, lng: -122.4016 });
  const [dropoffAddress, setDropoffAddress] = useState("Central International Airport - Terminal 1");
  const [dropoffCoords, setDropoffCoords] = useState({ lat: 37.6215, lng: -122.3795 });
  const [selectedService, setSelectedService] = useState("standard");
  const [paymentMethod, setPaymentMethod] = useState<"WALLET" | "CARD_SANDBOX" | "CASH">("WALLET");
  const [quote, setQuote] = useState<FareQuote | null>(null);
  const [activeRideId, setActiveRideId] = useState<string | null>(null);
  const [receiptOpen, setReceiptOpen] = useState(false);
  const [quoteBtnState, setQuoteBtnState] = useState<ButtonState>("idle");
  const [bookBtnState, setBookBtnState] = useState<ButtonState>("idle");

  // Ensure passenger profile exists
  useQuery({
    queryKey: ["passenger-me"],
    queryFn: () => apiFetch("/api/v1/passengers/me"),
  });

  const { data: serviceTypesData } = useQuery({
    queryKey: ["service-types"],
    queryFn: () => apiFetch<{ service_types: ServiceType[] }>("/api/v1/pricing/service-types"),
  });

  const { data: poisData } = useQuery({
    queryKey: ["pois"],
    queryFn: () =>
      apiFetch<{
        pois: {
          id: string;
          name: string;
          latitude: number;
          longitude: number;
          entrances: { id: string; entrance_name: string; latitude: number; longitude: number }[];
        }[];
      }>("/api/v1/locations/pois"),
  });

  const { data: activeRide } = useQuery({
    queryKey: ["ride", activeRideId],
    queryFn: () => apiFetch<Ride>(`/api/v1/rides/${activeRideId}`),
    enabled: !!activeRideId,
    refetchInterval: (q) => {
      const st = q.state.data?.status;
      if (st === "COMPLETED" && q.state.data?.payment_status === "PAID") return false;
      if (st === "CANCELLED" || st === "NO_DRIVER_FOUND") return false;
      return 2500;
    },
  });

  const { data: driverInfo } = useQuery({
    queryKey: ["driver-info", activeRide?.driver_account_id],
    queryFn: () => apiFetch<DriverInfo>(`/api/v1/drivers/by-account/${activeRide?.driver_account_id}`),
    enabled: !!activeRide?.driver_account_id,
  });

  const { data: driverLoc } = useQuery({
    queryKey: ["driver-loc", activeRide?.driver_account_id],
    queryFn: () =>
      apiFetch<{ latitude: number; longitude: number; updated_at: string }>(
        `/api/v1/locations/drivers/${activeRide?.driver_account_id}`
      ),
    enabled:
      !!activeRide?.driver_account_id &&
      ["DRIVER_ASSIGNED", "DRIVER_ARRIVING", "DRIVER_ARRIVED", "IN_PROGRESS"].includes(activeRide?.status || ""),
    refetchInterval: 4000,
  });

  const getQuote = async () => {
    setQuoteBtnState("loading");
    try {
      const res = await apiFetch<FareQuote>("/api/v1/pricing/quotes", {
        method: "POST",
        body: JSON.stringify({
          service_type_code: selectedService,
          pickup_lat: pickupCoords.lat,
          pickup_lng: pickupCoords.lng,
          dropoff_lat: dropoffCoords.lat,
          dropoff_lng: dropoffCoords.lng,
        }),
      });
      setQuote(res);
      setQuoteBtnState("idle");
    } catch (err: any) {
      setQuoteBtnState("error");
      toast.error(err?.message || "Failed to calculate fare");
      setTimeout(() => setQuoteBtnState("idle"), 1500);
    }
  };

  const requestRide = async () => {
    if (!quote) return;
    setBookBtnState("loading");
    try {
      const res = await apiFetch<Ride>("/api/v1/rides", {
        method: "POST",
        body: JSON.stringify({
          fare_quote_id: quote.id,
          payment_method: paymentMethod,
          pickup_lat: pickupCoords.lat,
          pickup_lng: pickupCoords.lng,
          pickup_address: pickupAddress,
          dropoff_lat: dropoffCoords.lat,
          dropoff_lng: dropoffCoords.lng,
          dropoff_address: dropoffAddress,
        }),
      });
      setActiveRideId(res.id);
      setBookBtnState("idle");
      toast.success("Searching for nearby drivers");
    } catch (err: any) {
      setBookBtnState("error");
      toast.error(err?.message || "Could not request ride");
      setTimeout(() => setBookBtnState("idle"), 1500);
    }
  };

  const cancelMutation = useMutation({
    mutationFn: () =>
      apiFetch(`/api/v1/rides/${activeRideId}/status`, {
        method: "POST",
        body: JSON.stringify({ status: "CANCELLED", reason: "Passenger cancelled" }),
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["ride", activeRideId] });
      toast.info("Ride cancelled");
    },
  });

  return (
    <MobileShell mode="passenger" title="Bavoo Taxi">
      {/* Interactive Route & Live Map Preview */}
      <div className="relative h-48 bg-neutral-900 text-white overflow-hidden flex flex-col justify-between p-4">
        <div
          className="absolute inset-0 opacity-20"
          style={{
            backgroundImage:
              "radial-gradient(circle at 25% 35%, #22c55e 0%, transparent 45%), radial-gradient(circle at 75% 65%, #38bdf8 0%, transparent 45%)",
          }}
        />
        <div className="relative z-10 flex items-center justify-between text-xs">
          <span className="px-2.5 py-1 rounded-full bg-white/10 backdrop-blur font-medium">
            {activeRide ? `Status: ${activeRide.status.replaceAll("_", " ")}` : "Metro Central Zone"}
          </span>
          {driverLoc && (
            <span className="px-2.5 py-1 rounded-full bg-emerald-500/20 text-emerald-300 font-mono text-[11px]">
              Driver GPS: {driverLoc.latitude.toFixed(4)}, {driverLoc.longitude.toFixed(4)}
            </span>
          )}
        </div>
        <div className="relative z-10 flex items-center gap-3 text-xs text-neutral-300">
          <Navigation className="h-4 w-4 text-emerald-400 shrink-0" />
          <span className="truncate">
            {pickupAddress} → {dropoffAddress}
          </span>
        </div>
      </div>

      <div className="p-4 space-y-4">
        {!activeRide || activeRide.status === "CANCELLED" ? (
          <>
            {/* Pickup & Dropoff */}
            <div className="rounded-2xl border border-border bg-card p-3.5 space-y-3">
              <div className="space-y-1">
                <label className="text-[11px] font-medium text-muted-foreground flex items-center gap-1.5">
                  <MapPin className="h-3.5 w-3.5 text-emerald-600" /> Pickup Location
                </label>
                <input
                  value={pickupAddress}
                  onChange={(e) => {
                    setPickupAddress(e.target.value);
                    setQuote(null);
                  }}
                  className="w-full px-3 py-2 rounded-xl border border-border bg-background text-sm"
                />
              </div>
              <div className="space-y-1">
                <label className="text-[11px] font-medium text-muted-foreground flex items-center gap-1.5">
                  <MapPin className="h-3.5 w-3.5 text-rose-600" /> Drop-off Destination
                </label>
                <input
                  value={dropoffAddress}
                  onChange={(e) => {
                    setDropoffAddress(e.target.value);
                    setQuote(null);
                  }}
                  className="w-full px-3 py-2 rounded-xl border border-border bg-background text-sm"
                />
              </div>

              {/* Exact POI Entrances Quick-Pick */}
              {poisData?.pois && poisData.pois.length > 0 && (
                <div className="pt-1">
                  <p className="text-[11px] text-muted-foreground mb-1.5">Precise Airport &amp; Transit Entrances:</p>
                  <div className="flex gap-1.5 overflow-x-auto pb-1 scrollbar-hide">
                    {poisData.pois.flatMap((poi) =>
                      poi.entrances.map((ent) => (
                        <button
                          key={ent.id}
                          type="button"
                          onClick={() => {
                            setDropoffAddress(`${poi.name} - ${ent.entrance_name}`);
                            setDropoffCoords({ lat: ent.latitude, lng: ent.longitude });
                            setQuote(null);
                          }}
                          className="shrink-0 px-2.5 py-1 rounded-full border border-border bg-background text-[11px] hover:bg-neutral-100"
                        >
                          {ent.entrance_name}
                        </button>
                      ))
                    )}
                  </div>
                </div>
              )}
            </div>

            {/* Service Categories */}
            <div className="space-y-2">
              <p className="text-xs font-semibold text-muted-foreground uppercase tracking-wider">Select Service</p>
              <div className="grid grid-cols-2 gap-2">
                {(serviceTypesData?.service_types ?? []).map((st) => (
                  <button
                    key={st.code}
                    type="button"
                    onClick={() => {
                      setSelectedService(st.code);
                      setQuote(null);
                    }}
                    className={`p-3 rounded-2xl border text-left transition-all ${
                      selectedService === st.code
                        ? "border-foreground bg-foreground/5 ring-1 ring-foreground"
                        : "border-border bg-card hover:border-border-strong"
                    }`}
                  >
                    <div className="flex items-center justify-between">
                      <span className="font-semibold text-sm">{st.display_name}</span>
                      <Car className="h-4 w-4 text-muted-foreground" />
                    </div>
                    <p className="text-[11px] text-muted-foreground mt-0.5 line-clamp-1">{st.description}</p>
                    <p className="text-xs font-medium mt-1.5">From {formatMoney(st.minimum_fare_minor, st.currency)}</p>
                  </button>
                ))}
              </div>
            </div>

            {/* Payment Method */}
            <div className="flex items-center justify-between rounded-2xl border border-border bg-card px-3.5 py-2.5">
              <span className="text-xs font-medium flex items-center gap-2">
                <CreditCard className="h-4 w-4 text-muted-foreground" /> Payment
              </span>
              <select
                value={paymentMethod}
                onChange={(e) => setPaymentMethod(e.target.value as any)}
                className="text-xs font-semibold bg-transparent focus:outline-none"
              >
                <option value="WALLET">Bavoo Taxi Wallet</option>
                <option value="CARD_SANDBOX">Card (Sandbox)</option>
                <option value="CASH">Cash</option>
              </select>
            </div>

            {/* Quote & Request CTA */}
            {!quote ? (
              <StatefulButton className="w-full h-12 rounded-xl" state={quoteBtnState} onClick={getQuote}>
                Get Fare Estimate
              </StatefulButton>
            ) : (
              <div className="rounded-2xl border border-foreground/20 bg-card p-4 space-y-3">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-xs text-muted-foreground">Estimated Fare</p>
                    <p className="text-2xl font-bold">{formatMoney(quote.total_amount_minor, quote.currency)}</p>
                  </div>
                  <div className="text-right text-xs text-muted-foreground">
                    <p>{(quote.distance_meters / 1000).toFixed(1)} km</p>
                    <p>~{Math.round(quote.duration_seconds / 60)} min</p>
                  </div>
                </div>
                <StatefulButton className="w-full h-12 rounded-xl" state={bookBtnState} onClick={requestRide}>
                  Confirm &amp; Request Bavoo Taxi
                </StatefulButton>
              </div>
            )}
          </>
        ) : (
          /* Active Ride Tracking Card */
          <div className="rounded-2xl border border-border bg-card p-4 space-y-4">
            {activeRide.status === "SEARCHING" && (
              <div className="flex flex-col items-center py-6 gap-3 text-center">
                <Loader variant="dots" size={28} />
                <div>
                  <h3 className="font-semibold text-base">Finding your driver...</h3>
                  <p className="text-xs text-muted-foreground mt-0.5">
                    Broadcasting offer to nearby approved drivers
                  </p>
                </div>
              </div>
            )}

            {driverInfo && (
              <div className="flex items-center justify-between p-3 rounded-xl bg-background border border-border">
                <div>
                  <p className="font-semibold text-sm">{driverInfo.full_name}</p>
                  <p className="text-xs text-muted-foreground">
                    {driverInfo.vehicle
                      ? `${driverInfo.vehicle.color} ${driverInfo.vehicle.make} ${driverInfo.vehicle.model} • ${driverInfo.vehicle.plate_number}`
                      : "Assigned Driver"}
                  </p>
                </div>
                <div className="flex items-center gap-1 text-xs font-semibold">
                  <Star className="h-3.5 w-3.5 fill-amber-400 text-amber-400" />
                  <span>{driverInfo.rating_avg.toFixed(1)}</span>
                </div>
              </div>
            )}

            <div className="flex items-center justify-between text-xs border-t border-border pt-3">
              <span className="text-muted-foreground">Fare ({activeRide.payment_method})</span>
              <span className="font-semibold text-sm">
                {formatMoney(activeRide.final_amount_minor, activeRide.currency)} •{" "}
                <span className="text-emerald-600">{activeRide.payment_status}</span>
              </span>
            </div>

            {activeRide.status === "COMPLETED" ? (
              <div className="grid grid-cols-2 gap-2">
                <button
                  type="button"
                  onClick={() => setReceiptOpen(true)}
                  className="h-11 rounded-xl border border-border bg-background text-xs font-semibold flex items-center justify-center gap-1.5"
                >
                  <Receipt className="h-4 w-4" /> View Receipt
                </button>
                <button
                  type="button"
                  onClick={() => {
                    setActiveRideId(null);
                    setQuote(null);
                  }}
                  className="h-11 rounded-xl bg-foreground text-background text-xs font-semibold"
                >
                  Book Another Ride
                </button>
              </div>
            ) : (
              ["REQUESTED", "SEARCHING", "DRIVER_ASSIGNED", "DRIVER_ARRIVING"].includes(activeRide.status) && (
                <button
                  type="button"
                  onClick={() => cancelMutation.mutate()}
                  className="w-full h-11 rounded-xl border border-rose-500/30 text-rose-600 text-xs font-semibold flex items-center justify-center gap-1.5"
                >
                  <XCircle className="h-4 w-4" /> Cancel Ride
                </button>
              )
            )}
          </div>
        )}
      </div>

      <BottomSheet
        open={receiptOpen}
        onOpenChange={setReceiptOpen}
        title="Ride Receipt"
        description="Official Bavoo Taxi trip summary"
      >
        {activeRide && (
          <div className="p-4 space-y-3 text-sm">
            <div className="flex justify-between">
              <span className="text-muted-foreground">Pickup</span>
              <span className="font-medium text-right max-w-[60%]">{activeRide.pickup_address}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-muted-foreground">Drop-off</span>
              <span className="font-medium text-right max-w-[60%]">{activeRide.dropoff_address}</span>
            </div>
            <div className="flex justify-between border-t border-border pt-3">
              <span className="text-muted-foreground">Total Paid ({activeRide.payment_method})</span>
              <span className="font-bold text-base">
                {formatMoney(activeRide.final_amount_minor, activeRide.currency)}
              </span>
            </div>
            <div className="flex justify-between text-xs">
              <span className="text-muted-foreground">Payment Status</span>
              <span className="font-semibold text-emerald-600">{activeRide.payment_status}</span>
            </div>
          </div>
        )}
      </BottomSheet>
    </MobileShell>
  );
}
