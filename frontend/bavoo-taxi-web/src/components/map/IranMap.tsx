import { useEffect, useRef } from "react";
import L from "leaflet";
import "leaflet/dist/leaflet.css";
import { Minus, Plus } from "lucide-react";

export interface Coords {
  lat: number;
  lng: number;
}

export interface NearbyDriverPin {
  driver_account_id: string;
  latitude: number;
  longitude: number;
}

interface IranMapProps {
  pickup: Coords;
  dropoff: Coords;
  driver?: Coords | null;
  nearbyDrivers?: NearbyDriverPin[];
  pinMode?: "pickup" | "dropoff" | null;
  pickupLabel?: string;
  dropoffLabel?: string;
  showRoute?: boolean;
  onCenterChange?: (coords: Coords) => void;
  className?: string;
}

const IRAN_BOUNDS: L.LatLngBoundsExpression = [
  [24.5, 44.0],
  [40.0, 63.5],
];

function curvedFallback(a: Coords, b: Coords): [number, number][] {
  const pts: [number, number][] = [];
  const midLat = (a.lat + b.lat) / 2 + (b.lng - a.lng) * 0.1;
  const midLng = (a.lng + b.lng) / 2 - (b.lat - a.lat) * 0.1;
  for (let i = 0; i <= 24; i++) {
    const t = i / 24;
    pts.push([
      (1 - t) * (1 - t) * a.lat + 2 * (1 - t) * t * midLat + t * t * b.lat,
      (1 - t) * (1 - t) * a.lng + 2 * (1 - t) * t * midLng + t * t * b.lng,
    ]);
  }
  return pts;
}

export function IranMap({
  pickup,
  dropoff,
  driver,
  nearbyDrivers = [],
  pinMode = null,
  pickupLabel,
  dropoffLabel,
  showRoute = true,
  onCenterChange,
  className = "",
}: IranMapProps) {
  const containerRef = useRef<HTMLDivElement | null>(null);
  const mapRef = useRef<L.Map | null>(null);
  const onCenterRef = useRef(onCenterChange);
  onCenterRef.current = onCenterChange;

  const layersRef = useRef<{
    pickup?: L.Marker;
    dropoff?: L.Marker;
    driver?: L.Marker;
    nearby: L.Marker[];
    routeGlow?: L.Polyline;
    routeLine?: L.Polyline;
  }>({ nearby: [] });
  const lastRouteKeyRef = useRef<string>("");

  useEffect(() => {
    if (!containerRef.current || mapRef.current) return;

    const map = L.map(containerRef.current, {
      center: [35.6997, 51.338],
      zoom: 13,
      minZoom: 5,
      maxZoom: 18,
      maxBounds: IRAN_BOUNDS,
      maxBoundsViscosity: 0.9,
      zoomControl: false,
      attributionControl: false,
      zoomAnimation: true,
      fadeAnimation: true,
    });

    // Grayscale dark OSM tiles with large keepBuffer so zooming never flickers/reloads
    L.tileLayer("https://tile.openstreetmap.org/{z}/{x}/{y}.png", {
      className: "bavoo-dark-osm-tiles",
      maxZoom: 19,
      keepBuffer: 8,
      updateWhenZooming: false,
      updateWhenIdle: false,
    }).addTo(map);

    map.on("moveend", () => {
      const c = map.getCenter();
      onCenterRef.current?.({ lat: c.lat, lng: c.lng });
    });

    mapRef.current = map;
    return () => {
      map.remove();
      mapRef.current = null;
    };
  }, []);

  // Center map on active pin target when entering pinMode
  useEffect(() => {
    const map = mapRef.current;
    if (!map || !pinMode) return;
    const target = pinMode === "pickup" ? pickup : dropoff;
    map.setView([target.lat, target.lng], 15, { animate: true });
  }, [pinMode]);

  // Render nearby online driver cars
  useEffect(() => {
    const map = mapRef.current;
    if (!map) return;
    layersRef.current.nearby.forEach((m) => m.remove());
    layersRef.current.nearby = nearbyDrivers.map((d) => {
      const carIcon = L.divIcon({
        className: "",
        iconSize: [24, 24],
        iconAnchor: [12, 12],
        html: `<div style="width:24px;height:24px;border-radius:9999px;background:#1c1c1e;border:1.5px solid rgba(255,255,255,0.28);display:flex;align-items:center;justify-content:center;box-shadow:0 4px 10px rgba(0,0,0,0.5);">
          <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="#F5F5F5" stroke-width="2.2"><path d="M5 17h14v-5l-2-5H7l-2 5v5z"/><circle cx="7.5" cy="17.5" r="1.5"/><circle cx="16.5" cy="17.5" r="1.5"/></svg>
        </div>`,
      });
      return L.marker([d.latitude, d.longitude], { icon: carIcon }).addTo(map);
    });
  }, [nearbyDrivers]);

  // Render route + pickup/dropoff callout pins
  useEffect(() => {
    const map = mapRef.current;
    if (!map) return;
    let cancelled = false;

    const clear = () => {
      layersRef.current.pickup?.remove();
      layersRef.current.dropoff?.remove();
      layersRef.current.driver?.remove();
      layersRef.current.routeGlow?.remove();
      layersRef.current.routeLine?.remove();
    };

    if (pinMode || !showRoute) {
      clear();
      return;
    }

    const drawRoute = (coords: [number, number][]) => {
      if (cancelled) return;
      clear();

      const pickupIcon = L.divIcon({
        className: "",
        iconSize: [16, 16],
        iconAnchor: [8, 8],
        html: `<div style="width:16px;height:16px;border-radius:9999px;background:#4ADE80;border:3px solid #151515;box-shadow:0 0 12px rgba(74,222,128,0.65);"></div>`,
      });
      const dropoffIcon = L.divIcon({
        className: "",
        iconSize: [14, 14],
        iconAnchor: [7, 7],
        html: `<div style="width:14px;height:14px;border-radius:3px;background:#F5F5F5;border:3px solid #151515;box-shadow:0 0 12px rgba(255,255,255,0.45);"></div>`,
      });

      layersRef.current.routeGlow = L.polyline(coords, {
        color: "#38BDF8",
        weight: 8,
        opacity: 0.22,
        lineCap: "round",
        lineJoin: "round",
      }).addTo(map);

      layersRef.current.routeLine = L.polyline(coords, {
        color: "#F5F5F5",
        weight: 3.5,
        opacity: 0.95,
        lineCap: "round",
        lineJoin: "round",
      }).addTo(map);

      const pMarker = L.marker([pickup.lat, pickup.lng], { icon: pickupIcon }).addTo(map);
      if (pickupLabel) {
        pMarker.bindTooltip(pickupLabel, {
          permanent: true,
          direction: "top",
          offset: [0, -10],
          className: "bavoo-map-pill",
        });
      }
      layersRef.current.pickup = pMarker;

      const dMarker = L.marker([dropoff.lat, dropoff.lng], { icon: dropoffIcon }).addTo(map);
      if (dropoffLabel) {
        dMarker.bindTooltip(dropoffLabel, {
          permanent: true,
          direction: "bottom",
          offset: [0, 10],
          className: "bavoo-map-pill",
        });
      }
      layersRef.current.dropoff = dMarker;

      if (driver) {
        const driverIcon = L.divIcon({
          className: "",
          iconSize: [24, 24],
          iconAnchor: [12, 12],
          html: `<div style="width:24px;height:24px;border-radius:9999px;background:#F59E0B;border:3px solid #151515;box-shadow:0 0 14px rgba(245,158,11,0.75);"></div>`,
        });
        layersRef.current.driver = L.marker([driver.lat, driver.lng], { icon: driverIcon }).addTo(map);
      }

      const routeKey = `${pickup.lat.toFixed(5)},${pickup.lng.toFixed(5)}->${dropoff.lat.toFixed(5)},${dropoff.lng.toFixed(5)}`;
      if (lastRouteKeyRef.current !== routeKey) {
        lastRouteKeyRef.current = routeKey;
        const bounds = L.latLngBounds(coords);
        if (driver) bounds.extend([driver.lat, driver.lng]);
        map.fitBounds(bounds, { padding: [44, 44], maxZoom: 14 });
      }
    };

    const controller = new AbortController();
    const osrmUrl = `https://router.project-osrm.org/route/v1/driving/${pickup.lng},${pickup.lat};${dropoff.lng},${dropoff.lat}?overview=full&geometries=geojson`;

    fetch(osrmUrl, { signal: controller.signal })
      .then((r) => r.json())
      .then((data) => {
        const raw: [number, number][] | undefined = data?.routes?.[0]?.geometry?.coordinates;
        if (raw && raw.length > 1) {
          drawRoute(raw.map(([lng, lat]) => [lat, lng]));
        } else {
          drawRoute(curvedFallback(pickup, dropoff));
        }
      })
      .catch(() => {
        if (!cancelled) drawRoute(curvedFallback(pickup, dropoff));
      });

    return () => {
      cancelled = true;
      controller.abort();
    };
  }, [pickup.lat, pickup.lng, dropoff.lat, dropoff.lng, driver?.lat, driver?.lng, pinMode, showRoute, pickupLabel, dropoffLabel]);

  return (
    <div className={`relative w-full h-full bg-[#151515] ${className}`}>
      <div ref={containerRef} className="w-full h-full" />

      {/* Uber-style fixed center pin when choosing pickup/dropoff spot */}
      {pinMode && (
        <div className="pointer-events-none absolute inset-0 z-[450] flex items-center justify-center">
          <div className="-translate-y-4 flex flex-col items-center">
            <div
              className={`h-8 w-8 rounded-full border-4 border-[#151515] shadow-xl flex items-center justify-center ${
                pinMode === "pickup" ? "bg-success" : "bg-primary"
              }`}
            >
              <div className="h-2 w-2 rounded-full bg-[#151515]" />
            </div>
            <div className="w-0.5 h-3 bg-foreground/80" />
          </div>
        </div>
      )}

      {/* Clean + / - Zoom Controls */}
      <div className="absolute right-3 top-14 z-[450] flex flex-col rounded-xl overflow-hidden border border-border glass-strong">
        <button
          type="button"
          onClick={() => mapRef.current?.zoomIn()}
          className="p-2 hover:bg-secondary/80 text-foreground border-b border-border"
          aria-label="Zoom in"
        >
          <Plus className="h-4 w-4" />
        </button>
        <button
          type="button"
          onClick={() => mapRef.current?.zoomOut()}
          className="p-2 hover:bg-secondary/80 text-foreground"
          aria-label="Zoom out"
        >
          <Minus className="h-4 w-4" />
        </button>
      </div>
    </div>
  );
}
