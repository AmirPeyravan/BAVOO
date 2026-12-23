import { useState } from "react";
import { Link } from "react-router-dom";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  MapPin,
  Car,
  Star,
  Receipt,
  XCircle,
  ShieldAlert,
  Tag,
  Wallet,
  ChevronLeft,
  Search,
} from "lucide-react";
import { MobileShell } from "@/layouts/MobileShell";
import { IranMap } from "@/components/map/IranMap";
import { StatefulButton, type ButtonState } from "@/components/motion/button/stateful";
import { Button } from "@/components/motion/button";
import { Input } from "@/components/motion/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/motion/select";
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
  const [stage, setStage] = useState<"where_to" | "choose_ride">("where_to");
  const [pickupAddress, setPickupAddress] = useState("Azadi Square - North Taxi Stand");
  const [pickupCoords, setPickupCoords] = useState({ lat: 35.7005, lng: 51.3385 });
  const [dropoffAddress, setDropoffAddress] = useState("Mehrabad International Airport - Terminal 1 & 2");
  const [dropoffCoords, setDropoffCoords] = useState({ lat: 35.6901, lng: 51.3142 });
  const [selectedService, setSelectedService] = useState("standard");
  const [paymentMethod, setPaymentMethod] = useState("WALLET");
  const [promoCode, setPromoCode] = useState("");
  const [quote, setQuote] = useState<FareQuote | null>(null);
  const [activeRideId, setActiveRideId] = useState<string | null>(null);
  const [receiptOpen, setReceiptOpen] = useState(false);
  const [sosOpen, setSosOpen] = useState(false);
  const [sosSummary, setSosSummary] = useState("Emergency assistance needed on active ride");
  const [rating, setRating] = useState(5);
  const [rated, setRated] = useState(false);
  const [quoteBtnState, setQuoteBtnState] = useState<ButtonState>("idle");
  const [bookBtnState, setBookBtnState] = useState<ButtonState>("idle");

  useQuery({
    queryKey: ["passenger-me"],
    queryFn: () => apiFetch("/api/v1/passengers/me"),
  });

  const { data: walletData } = useQuery({
    queryKey: ["wallet-me"],
    queryFn: () => apiFetch<{ balance_minor: number; currency: string }>("/api/v1/payments/wallet/me"),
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

  const getQuote = async (svcCode = selectedService) => {
    setQuoteBtnState("loading");
    try {
      const res = await apiFetch<FareQuote>("/api/v1/pricing/quotes", {
        method: "POST",
        body: JSON.stringify({
          service_type_code: svcCode,
          pickup_lat: pickupCoords.lat,
          pickup_lng: pickupCoords.lng,
          dropoff_lat: dropoffCoords.lat,
          dropoff_lng: dropoffCoords.lng,
          promo_code: promoCode.trim(),
        }),
      });
      setQuote(res);
      setStage("choose_ride");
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

  const rateMutation = useMutation({
    mutationFn: (stars: number) =>
      apiFetch(`/api/v1/rides/${activeRideId}/feedback`, {
        method: "POST",
        body: JSON.stringify({ rating: stars, comment: "Rated in Bavoo Taxi app" }),
      }),
    onSuccess: () => {
      setRated(true);
      toast.success("Thank you for your rating");
    },
  });

  const sosMutation = useMutation({
    mutationFn: () =>
      apiFetch("/api/v1/operations/safety-incidents", {
        method: "POST",
        body: JSON.stringify({ ride_id: activeRideId, severity: "CRITICAL", summary: sosSummary }),
      }),
    onSuccess: () => {
      setSosOpen(false);
      toast.success("Safety alert sent to Bavoo Safety Team");
    },
  });

  return (
    <MobileShell
      mode="passenger"
      title="Bavoo Taxi"
      fullBleed
      headerRight={
        <div className="flex items-center gap-2">
          <Link
            to="/passenger/wallet"
            className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-secondary border border-border text-xs font-medium hover:border-border-strong transition-colors"
          >
            <Wallet className="h-3.5 w-3.5 text-success" />
            <span>{formatMoney(walletData?.balance_minor ?? 0, walletData?.currency ?? "USD")}</span>
          </Link>
          {activeRide && activeRide.status !== "COMPLETED" && activeRide.status !== "CANCELLED" && (
            <Button
              size="sm"
              variant="secondary"
              className="text-destructive border border-destructive/30"
              onClick={() => setSosOpen(true)}
            >
              <ShieldAlert className="h-3.5 w-3.5 mr-1" /> SOS
            </Button>
          )}
        </div>
      }
    >
      {/* Full-bleed Uber-style interactive Iran OpenStreetMap */}
      <div className="relative flex-1 min-h-[calc(100dvh-7.5rem)] w-full overflow-hidden">
        <IranMap
          pickup={pickupCoords}
          dropoff={dropoffCoords}
          driver={driverLoc ? { lat: driverLoc.latitude, lng: driverLoc.longitude } : null}
          onMapClick={(c) => {
            if (activeRide && activeRide.status !== "CANCELLED") return;
            setDropoffCoords(c);
            setDropoffAddress(`Pinned (${c.lat.toFixed(4)}, ${c.lng.toFixed(4)})`);
            setQuote(null);
          }}
        />

        {/* Floating Top Status Pill */}
        <div className="pointer-events-none absolute top-3 left-3 right-3 z-[400] flex items-center justify-between text-[11px]">
          <span className="px-3 py-1 rounded-full glass-strong border border-border font-medium">
            {activeRide ? activeRide.status.replaceAll("_", " ") : "Tehran, Iran • Tap map to pin destination"}
          </span>
          {driverLoc && (
            <span className="px-2.5 py-1 rounded-full glass-strong border border-border font-mono text-success">
              Driver Live
            </span>
          )}
        </div>

        {/* Floating Bottom Uber-Style Sheet */}
        <div className="absolute inset-x-3 bottom-3 z-[400] rounded-3xl glass-strong border border-border p-4 shadow-2xl space-y-3 max-h-[62dvh] overflow-y-auto scrollbar-hide">
          {!activeRide || activeRide.status === "CANCELLED" ? (
            stage === "where_to" ? (
              <>
                <div className="flex items-center justify-between">
                  <h2 className="text-base font-semibold tracking-tight flex items-center gap-2">
                    <Search className="h-4 w-4 text-muted-foreground" /> Where to?
                  </h2>
                  <span className="text-[11px] text-muted-foreground">Tehran Metro</span>
                </div>

                <div className="space-y-2.5">
                  <Input
                    value={pickupAddress}
                    onChange={(v) => {
                      setPickupAddress(v);
                      setQuote(null);
                    }}
                    placeholder="Pickup location"
                    leftIcon={<MapPin className="h-4 w-4 text-success" />}
                  />
                  <Input
                    value={dropoffAddress}
                    onChange={(v) => {
                      setDropoffAddress(v);
                      setQuote(null);
                    }}
                    placeholder="Where to?"
                    leftIcon={<MapPin className="h-4 w-4 text-accent" />}
                  />
                </div>

                {poisData?.pois && poisData.pois.length > 0 && (
                  <div className="flex gap-1.5 overflow-x-auto pb-0.5 scrollbar-hide">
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
                          className="shrink-0 px-2.5 py-1.5 rounded-full border border-border bg-secondary/80 text-[11px] hover:border-border-strong transition-colors"
                        >
                          {poi.name.split(" ")[0]} • {ent.entrance_name}
                        </button>
                      ))
                    )}
                  </div>
                )}

                <StatefulButton className="w-full h-11 rounded-xl" state={quoteBtnState} onClick={() => getQuote()}>
                  Choose a Ride
                </StatefulButton>
              </>
            ) : (
              <>
                <div className="flex items-center justify-between">
                  <button
                    type="button"
                    onClick={() => setStage("where_to")}
                    className="inline-flex items-center gap-1 text-xs text-muted-foreground hover:text-foreground"
                  >
                    <ChevronLeft className="h-4 w-4" /> Edit route
                  </button>
                  {quote && (
                    <span className="text-xs text-muted-foreground">
                      {(quote.distance_meters / 1000).toFixed(1)} km • ~{Math.round(quote.duration_seconds / 60)} min
                    </span>
                  )}
                </div>

                <div className="flex gap-2 overflow-x-auto pb-1 scrollbar-hide">
                  {(serviceTypesData?.service_types ?? []).map((st) => (
                    <button
                      key={st.code}
                      type="button"
                      onClick={() => {
                        setSelectedService(st.code);
                        getQuote(st.code);
                      }}
                      className={`shrink-0 w-32 p-3 rounded-2xl border text-left transition-all ${
                        selectedService === st.code
                          ? "border-primary bg-primary/10"
                          : "border-border bg-card hover:border-border-strong"
                      }`}
                    >
                      <div className="flex items-center justify-between">
                        <Car className="h-4 w-4 text-foreground" />
                        <span className="text-[10px] text-muted-foreground">{st.max_passengers}p</span>
                      </div>
                      <p className="font-semibold text-xs mt-1.5">{st.display_name}</p>
                      <p className="text-[11px] text-muted-foreground mt-0.5">
                        From {formatMoney(st.minimum_fare_minor, st.currency)}
                      </p>
                    </button>
                  ))}
                </div>

                <div className="grid grid-cols-2 gap-2">
                  <Select value={paymentMethod} onValueChange={setPaymentMethod}>
                    <SelectTrigger className="w-full">
                      <SelectValue placeholder="Payment" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="WALLET">Taxi Wallet</SelectItem>
                      <SelectItem value="CARD_SANDBOX">Card</SelectItem>
                      <SelectItem value="CASH">Cash</SelectItem>
                    </SelectContent>
                  </Select>
                  <Input
                    value={promoCode}
                    onChange={(v) => setPromoCode(v)}
                    placeholder="Promo (BAVOO20)"
                    leftIcon={<Tag className="h-3.5 w-3.5 text-muted-foreground" />}
                  />
                </div>

                {quote && (
                  <div className="flex items-center justify-between pt-1">
                    <div>
                      <p className="text-[11px] text-muted-foreground">Total Fare</p>
                      <p className="text-xl font-bold">{formatMoney(quote.total_amount_minor, quote.currency)}</p>
                    </div>
                    <StatefulButton
                      className="h-11 px-6 rounded-xl"
                      state={bookBtnState}
                      onClick={requestRide}
                    >
                      Request {selectedService.toUpperCase()}
                    </StatefulButton>
                  </div>
                )}
              </>
            )
          ) : (
            <div className="space-y-3">
              {activeRide.status === "SEARCHING" && (
                <div className="flex items-center gap-3 py-2">
                  <Loader variant="dots" size={24} />
                  <div>
                    <h3 className="font-semibold text-sm">Connecting you to a driver...</h3>
                    <p className="text-xs text-muted-foreground">Broadcasting to nearby Tehran drivers</p>
                  </div>
                </div>
              )}

              {driverInfo && (
                <div className="flex items-center justify-between p-3 rounded-2xl bg-card border border-border">
                  <div>
                    <p className="font-semibold text-sm">{driverInfo.full_name}</p>
                    <p className="text-xs text-muted-foreground">
                      {driverInfo.vehicle
                        ? `${driverInfo.vehicle.color} ${driverInfo.vehicle.make} ${driverInfo.vehicle.model} • ${driverInfo.vehicle.plate_number}`
                        : "Assigned Driver"}
                    </p>
                  </div>
                  <div className="flex items-center gap-1 text-xs font-semibold">
                    <Star className="h-3.5 w-3.5 fill-warning text-warning" />
                    <span>{driverInfo.rating_avg.toFixed(1)}</span>
                  </div>
                </div>
              )}

              <div className="flex items-center justify-between text-xs border-t border-border pt-2.5">
                <span className="text-muted-foreground">Fare ({activeRide.payment_method})</span>
                <span className="font-semibold text-sm">
                  {formatMoney(activeRide.final_amount_minor, activeRide.currency)} •{" "}
                  <span className="text-success">{activeRide.payment_status}</span>
                </span>
              </div>

              {activeRide.status === "COMPLETED" ? (
                <div className="space-y-2.5">
                  {!rated && (
                    <div className="p-2.5 rounded-xl bg-secondary border border-border flex items-center justify-between">
                      <span className="text-xs font-medium">Rate your driver</span>
                      <div className="flex items-center gap-1">
                        {[1, 2, 3, 4, 5].map((s) => (
                          <button
                            key={s}
                            type="button"
                            onClick={() => {
                              setRating(s);
                              rateMutation.mutate(s);
                            }}
                            className="p-1"
                          >
                            <Star
                              className={`h-4 w-4 ${s <= rating ? "fill-warning text-warning" : "text-muted-foreground"}`}
                            />
                          </button>
                        ))}
                      </div>
                    </div>
                  )}
                  <div className="grid grid-cols-2 gap-2">
                    <Button variant="secondary" className="h-10 rounded-xl" onClick={() => setReceiptOpen(true)}>
                      <Receipt className="h-4 w-4 mr-1.5" /> Receipt
                    </Button>
                    <Button
                      className="h-10 rounded-xl"
                      onClick={() => {
                        setActiveRideId(null);
                        setQuote(null);
                        setRated(false);
                        setStage("where_to");
                      }}
                    >
                      New Ride
                    </Button>
                  </div>
                </div>
              ) : (
                ["REQUESTED", "SEARCHING", "DRIVER_ASSIGNED", "DRIVER_ARRIVING"].includes(activeRide.status) && (
                  <Button
                    variant="secondary"
                    className="w-full h-10 rounded-xl text-destructive border border-destructive/30"
                    onClick={() => cancelMutation.mutate()}
                  >
                    <XCircle className="h-4 w-4 mr-1.5" /> Cancel Ride
                  </Button>
                )
              )}
            </div>
          )}
        </div>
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
              <span className="font-semibold text-success">{activeRide.payment_status}</span>
            </div>
          </div>
        )}
      </BottomSheet>

      <BottomSheet
        open={sosOpen}
        onOpenChange={setSosOpen}
        title="Emergency SOS"
        description="Alert Bavoo Safety Operations immediately"
      >
        <div className="p-4 space-y-3">
          <Input label="Incident Summary" value={sosSummary} onChange={setSosSummary} />
          <StatefulButton
            className="w-full h-11 rounded-xl"
            state={sosMutation.isPending ? "loading" : "idle"}
            onClick={() => sosMutation.mutate()}
          >
            Send Emergency Alert
          </StatefulButton>
        </div>
      </BottomSheet>
    </MobileShell>
  );
}
