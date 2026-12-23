import { useState } from "react";
import { Link } from "react-router-dom";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  MapPin,
  Star,
  Receipt,
  XCircle,
  ShieldAlert,
  Tag,
  Wallet,
  ChevronLeft,
  Search,
  Clock,
  Users,
  Crosshair,
  MessageCircle,
  Plus,
} from "lucide-react";
import { MobileShell } from "@/layouts/MobileShell";
import { IranMap, type Coords, type NearbyDriverPin } from "@/components/map/IranMap";
import { VehicleIcon } from "@/components/brand/VehicleIcons";
import { RideChatSheet } from "@/components/chat/RideChatSheet";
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
  const [stage, setStage] = useState<"where_to" | "pin_pickup" | "pin_dropoff" | "choose_ride">("where_to");
  const [pickupAddress, setPickupAddress] = useState("Azadi Square - North Taxi Stand");
  const [pickupCoords, setPickupCoords] = useState<Coords>({ lat: 35.7005, lng: 51.3385 });
  const [dropoffAddress, setDropoffAddress] = useState("Mehrabad Airport - Terminal 1 & 2");
  const [dropoffCoords, setDropoffCoords] = useState<Coords>({ lat: 35.6901, lng: 51.3142 });
  const [pinDraft, setPinDraft] = useState<Coords>({ lat: 35.7005, lng: 51.3385 });

  const [selectedService, setSelectedService] = useState("standard");
  const [paymentMethod, setPaymentMethod] = useState("WALLET");
  const [promoCode, setPromoCode] = useState("");
  const [pickupTiming, setPickupTiming] = useState<"now" | "later">("now");
  const [quotesByCode, setQuotesByCode] = useState<Record<string, FareQuote>>({});
  const [activeRideId, setActiveRideId] = useState<string | null>(null);
  const [receiptOpen, setReceiptOpen] = useState(false);
  const [sosOpen, setSosOpen] = useState(false);
  const [chatOpen, setChatOpen] = useState(false);
  const [stopOpen, setStopOpen] = useState(false);
  const [stopAddr, setStopAddr] = useState("");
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

  // Live nearby online drivers shown on the map
  const { data: nearbyData } = useQuery({
    queryKey: ["nearby-drivers", pickupCoords.lat, pickupCoords.lng],
    queryFn: () =>
      apiFetch<{ drivers: NearbyDriverPin[] }>(
        `/api/v1/locations/drivers/nearby?lat=${pickupCoords.lat}&lng=${pickupCoords.lng}&radius_km=15`
      ),
    refetchInterval: 6000,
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

  const loadAllQuotes = async () => {
    const types = serviceTypesData?.service_types ?? [
      { code: "eco" },
      { code: "standard" },
      { code: "comfort" },
      { code: "xl" },
    ];
    setQuoteBtnState("loading");
    try {
      const results = await Promise.all(
        types.map((t) =>
          apiFetch<FareQuote>("/api/v1/pricing/quotes", {
            method: "POST",
            body: JSON.stringify({
              service_type_code: t.code,
              pickup_lat: pickupCoords.lat,
              pickup_lng: pickupCoords.lng,
              dropoff_lat: dropoffCoords.lat,
              dropoff_lng: dropoffCoords.lng,
              promo_code: promoCode.trim(),
            }),
          })
        )
      );
      const map: Record<string, FareQuote> = {};
      results.forEach((q) => {
        map[q.service_type_code] = q;
      });
      setQuotesByCode(map);
      setStage("choose_ride");
      setQuoteBtnState("idle");
    } catch (err: any) {
      setQuoteBtnState("error");
      toast.error(err?.message || "Failed to calculate fares");
      setTimeout(() => setQuoteBtnState("idle"), 1500);
    }
  };

  const selectedQuote = quotesByCode[selectedService];

  const requestRide = async () => {
    if (!selectedQuote) return;
    setBookBtnState("loading");
    try {
      const res = await apiFetch<Ride>("/api/v1/rides", {
        method: "POST",
        body: JSON.stringify({
          fare_quote_id: selectedQuote.id,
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

  const addStopMutation = useMutation({
    mutationFn: () =>
      apiFetch(`/api/v1/rides/${activeRideId}/stops`, {
        method: "POST",
        body: JSON.stringify({ address: stopAddr, lat: pickupCoords.lat, lng: pickupCoords.lng }),
      }),
    onSuccess: () => {
      setStopOpen(false);
      setStopAddr("");
      toast.success("Stop added to ride");
    },
    onError: (e: any) => toast.error(e?.message || "Could not add stop"),
  });

  const isPinMode = stage === "pin_pickup" ? "pickup" : stage === "pin_dropoff" ? "dropoff" : null;
  const activeTypes = serviceTypesData?.service_types ?? [];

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
      <div className="relative flex-1 flex flex-col min-h-[calc(100dvh-7.5rem)] w-full overflow-hidden">
        {/* Top Map Area (Full screen in where_to/pinMode, Top ~44% in choose_ride like Uber) */}
        <div
          className={`relative w-full transition-all duration-300 ${
            !activeRide && stage === "choose_ride" ? "h-[42dvh]" : "flex-1 min-h-[55dvh]"
          }`}
        >
          <IranMap
            pickup={pickupCoords}
            dropoff={dropoffCoords}
            driver={driverLoc ? { lat: driverLoc.latitude, lng: driverLoc.longitude } : null}
            nearbyDrivers={nearbyData?.drivers ?? []}
            pinMode={isPinMode}
            showRoute={stage === "choose_ride" || !!activeRide}
            pickupLabel={
              stage === "choose_ride" && selectedQuote
                ? `From ${pickupAddress.split("-")[0].trim()} • ~${Math.round(selectedQuote.duration_seconds / 60)} min`
                : undefined
            }
            dropoffLabel={stage === "choose_ride" ? `To ${dropoffAddress.split("-")[0].trim()}` : undefined}
            onCenterChange={(c) => {
              if (isPinMode) setPinDraft(c);
            }}
          />

          {/* Top Left Back / Status Pill */}
          <div className="absolute top-3 left-3 z-[450] flex items-center gap-2">
            {(stage === "choose_ride" || isPinMode) && !activeRide ? (
              <button
                type="button"
                onClick={() => setStage("where_to")}
                className="h-9 w-9 rounded-full glass-strong border border-border flex items-center justify-center hover:border-border-strong"
                aria-label="Back"
              >
                <ChevronLeft className="h-4 w-4" />
              </button>
            ) : (
              <span className="px-3 py-1 rounded-full glass-strong border border-border text-[11px] font-medium">
                {activeRide
                  ? activeRide.status.replaceAll("_", " ")
                  : `Tehran • ${(nearbyData?.drivers?.length ?? 0)} drivers nearby`}
              </span>
            )}
          </div>
        </div>

        {/* Bottom Panel (Uber-style docked sheet in choose_ride, floating glass in where_to/pinMode) */}
        {!activeRide || activeRide.status === "CANCELLED" ? (
          isPinMode ? (
            <div className="p-4 bg-card border-t border-border space-y-3 z-20">
              <div>
                <h2 className="text-base font-semibold">
                  {isPinMode === "pickup" ? "Choose your pickup spot" : "Choose your destination"}
                </h2>
                <p className="text-xs text-muted-foreground font-mono mt-0.5">
                  {pinDraft.lat.toFixed(5)}, {pinDraft.lng.toFixed(5)}
                </p>
              </div>
              <Button
                className="w-full h-11 rounded-xl"
                onClick={() => {
                  const label = `Pinned (${pinDraft.lat.toFixed(4)}, ${pinDraft.lng.toFixed(4)})`;
                  if (isPinMode === "pickup") {
                    setPickupCoords(pinDraft);
                    setPickupAddress(label);
                  } else {
                    setDropoffCoords(pinDraft);
                    setDropoffAddress(label);
                  }
                  setStage("where_to");
                }}
              >
                {isPinMode === "pickup" ? "Confirm pickup" : "Confirm destination"}
              </Button>
              <Button variant="ghost" className="w-full h-9 text-xs" onClick={() => setStage("where_to")}>
                Cancel
              </Button>
            </div>
          ) : stage === "where_to" ? (
            <div className="absolute inset-x-3 bottom-3 z-[450] rounded-3xl glass-strong border border-border p-4 shadow-2xl space-y-3">
              <div className="flex items-center justify-between">
                <h2 className="text-base font-semibold tracking-tight flex items-center gap-2">
                  <Search className="h-4 w-4 text-muted-foreground" /> Where to?
                </h2>
                <span className="text-[11px] text-muted-foreground">Tehran, Iran</span>
              </div>

              <div className="space-y-2">
                <div className="flex items-center gap-2">
                  <div className="flex-1">
                    <Input
                      value={pickupAddress}
                      onChange={setPickupAddress}
                      placeholder="Pickup location"
                      leftIcon={<MapPin className="h-4 w-4 text-success" />}
                    />
                  </div>
                  <Button
                    size="icon"
                    variant="secondary"
                    className="h-10 w-10 shrink-0 rounded-xl"
                    title="Set pickup on map"
                    onClick={() => {
                      setPinDraft(pickupCoords);
                      setStage("pin_pickup");
                    }}
                  >
                    <Crosshair className="h-4 w-4" />
                  </Button>
                </div>

                <div className="flex items-center gap-2">
                  <div className="flex-1">
                    <Input
                      value={dropoffAddress}
                      onChange={setDropoffAddress}
                      placeholder="Where to?"
                      leftIcon={<MapPin className="h-4 w-4 text-primary" />}
                    />
                  </div>
                  <Button
                    size="icon"
                    variant="secondary"
                    className="h-10 w-10 shrink-0 rounded-xl"
                    title="Set destination on map"
                    onClick={() => {
                      setPinDraft(dropoffCoords);
                      setStage("pin_dropoff");
                    }}
                  >
                    <Crosshair className="h-4 w-4" />
                  </Button>
                </div>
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
                        }}
                        className="shrink-0 px-2.5 py-1.5 rounded-full border border-border bg-secondary/80 text-[11px] hover:border-border-strong transition-colors"
                      >
                        {poi.name.split(" ")[0]} • {ent.entrance_name}
                      </button>
                    ))
                  )}
                </div>
              )}

              <StatefulButton className="w-full h-11 rounded-xl" state={quoteBtnState} onClick={loadAllQuotes}>
                Choose a ride
              </StatefulButton>
            </div>
          ) : (
            /* Uber-style "Choose a ride" vertical list */
            <div className="flex-1 bg-background border-t border-border flex flex-col justify-between p-4 space-y-3 z-20">
              <div className="flex items-center justify-between">
                <h2 className="text-sm font-semibold">Choose a ride</h2>
                <button
                  type="button"
                  onClick={() => setPickupTiming((t) => (t === "now" ? "later" : "now"))}
                  className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-secondary border border-border text-[11px] font-medium"
                >
                  <Clock className="h-3 w-3" />
                  {pickupTiming === "now" ? "Pickup now" : "Schedule (+30m)"}
                </button>
              </div>

              <div className="space-y-1.5 max-h-[26dvh] overflow-y-auto scrollbar-hide">
                {activeTypes.map((st) => {
                  const q = quotesByCode[st.code];
                  const isSelected = selectedService === st.code;
                  return (
                    <button
                      key={st.code}
                      type="button"
                      onClick={() => setSelectedService(st.code)}
                      className={`w-full flex items-center justify-between px-3 py-2.5 rounded-2xl border transition-all text-left ${
                        isSelected
                          ? "border-primary bg-primary/10"
                          : "border-transparent bg-card/60 hover:border-border"
                      }`}
                    >
                      <div className="flex items-center gap-3 min-w-0">
                        <VehicleIcon code={st.code} className="w-14 h-9 shrink-0" />
                        <div className="min-w-0">
                          <div className="flex items-center gap-1.5">
                            <span className="font-semibold text-sm">{st.display_name}</span>
                            <span className="inline-flex items-center gap-0.5 text-[11px] text-muted-foreground">
                              <Users className="h-3 w-3" /> {st.max_passengers}
                            </span>
                          </div>
                          <p className="text-[11px] text-muted-foreground truncate">
                            {q ? `${Math.round(q.duration_seconds / 60)} min • ${(q.distance_meters / 1000).toFixed(1)} km` : st.description}
                          </p>
                        </div>
                      </div>
                      <span className="font-bold text-sm shrink-0 ml-2">
                        {q ? formatMoney(q.total_amount_minor, q.currency) : formatMoney(st.minimum_fare_minor, st.currency)}
                      </span>
                    </button>
                  );
                })}
              </div>

              <div className="grid grid-cols-2 gap-2 pt-1 border-t border-border">
                <Select value={paymentMethod} onValueChange={setPaymentMethod}>
                  <SelectTrigger className="w-full h-9 text-xs">
                    <SelectValue placeholder="Payment" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="WALLET">Taxi Wallet</SelectItem>
                    <SelectItem value="CARD_SANDBOX">Card (Sandbox)</SelectItem>
                    <SelectItem value="CASH">Cash</SelectItem>
                  </SelectContent>
                </Select>
                <div className="flex gap-1">
                  <Input
                    value={promoCode}
                    onChange={setPromoCode}
                    placeholder="BAVOO20"
                    leftIcon={<Tag className="h-3.5 w-3.5 text-muted-foreground" />}
                  />
                  {promoCode.trim() && (
                    <Button size="sm" variant="secondary" onClick={loadAllQuotes} className="shrink-0">
                      Apply
                    </Button>
                  )}
                </div>
              </div>

              <StatefulButton className="w-full h-11 rounded-xl" state={bookBtnState} onClick={requestRide}>
                Request {activeTypes.find((t) => t.code === selectedService)?.display_name ?? "Bavoo Taxi"}
              </StatefulButton>
            </div>
          )
        ) : (
          /* Active Ride Sheet */
          <div className="absolute inset-x-3 bottom-3 z-[450] rounded-3xl glass-strong border border-border p-4 shadow-2xl space-y-3">
            {activeRide.status === "SEARCHING" && (
              <div className="flex items-center gap-3 py-1">
                <Loader variant="dots" size={24} />
                <div>
                  <h3 className="font-semibold text-sm">Connecting you to a driver...</h3>
                  <p className="text-xs text-muted-foreground">Broadcasting to nearby Tehran drivers</p>
                </div>
              </div>
            )}

            {driverInfo && (
              <div className="flex items-center justify-between p-3 rounded-2xl bg-card border border-border">
                <div className="flex items-center gap-3">
                  <VehicleIcon code={activeRide.service_type_code} className="w-12 h-8 shrink-0" />
                  <div>
                    <p className="font-semibold text-sm">{driverInfo.full_name}</p>
                    <p className="text-xs text-muted-foreground">
                      {driverInfo.vehicle
                        ? `${driverInfo.vehicle.color} ${driverInfo.vehicle.make} ${driverInfo.vehicle.model} • ${driverInfo.vehicle.plate_number}`
                        : "Assigned Driver"}
                    </p>
                  </div>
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
                      setRated(false);
                      setStage("where_to");
                    }}
                  >
                    New Ride
                  </Button>
                </div>
              </div>
            ) : (
              ["REQUESTED", "SEARCHING", "DRIVER_ASSIGNED", "DRIVER_ARRIVING", "DRIVER_ARRIVED", "IN_PROGRESS"].includes(activeRide.status) && (
                <div className="flex gap-2">
                  {activeRide.driver_account_id && (
                    <Button variant="secondary" className="h-10 rounded-xl flex-1" onClick={() => setChatOpen(true)}>
                      <MessageCircle className="h-4 w-4 mr-1.5" /> Chat
                    </Button>
                  )}
                  <Button variant="secondary" className="h-10 rounded-xl flex-1" onClick={() => setStopOpen(true)}>
                    <Plus className="h-4 w-4 mr-1.5" /> Add Stop
                  </Button>
                  {["REQUESTED", "SEARCHING", "DRIVER_ASSIGNED", "DRIVER_ARRIVING"].includes(activeRide.status) && (
                    <Button
                      variant="secondary"
                      className="h-10 rounded-xl text-destructive border border-destructive/30 px-3"
                      onClick={() => cancelMutation.mutate()}
                    >
                      <XCircle className="h-4 w-4" />
                    </Button>
                  )}
                </div>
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

      {activeRideId && (
        <RideChatSheet rideId={activeRideId} open={chatOpen} onOpenChange={setChatOpen} selfRole="passenger" />
      )}

      <BottomSheet open={stopOpen} onOpenChange={setStopOpen} title="Add Stop" description="Add an intermediate stop">
        <div className="p-4 space-y-3">
          <Input label="Stop Address" value={stopAddr} onChange={setStopAddr} placeholder="Valiasr Square, Tehran" />
          <StatefulButton
            className="w-full h-11 rounded-xl"
            state={addStopMutation.isPending ? "loading" : "idle"}
            onClick={() => addStopMutation.mutate()}
          >
            Confirm Stop
          </StatefulButton>
        </div>
      </BottomSheet>
    </MobileShell>
  );
}
