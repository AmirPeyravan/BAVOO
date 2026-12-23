import { useEffect, useRef } from "react";
import L from "leaflet";
import "leaflet/dist/leaflet.css";

interface Coords {
  lat: number;
  lng: number;
}

interface IranMapProps {
  pickup: Coords;
  dropoff: Coords;
  driver?: Coords | null;
  onMapClick?: (coords: Coords) => void;
  className?: string;
}

const IRAN_BOUNDS: L.LatLngBoundsExpression = [
  [24.5, 44.0],
  [40.0, 63.5],
];

// Smooth curved fallback if OSRM is unreachable
function curvedFallback(a: Coords, b: Coords): [number, number][] {
  const pts: [number, number][] = [];
  const midLat = (a.lat + b.lat) / 2 + (b.lng - a.lng) * 0.12;
  const midLng = (a.lng + b.lng) / 2 - (b.lat - a.lat) * 0.12;
  for (let i = 0; i <= 24; i++) {
    const t = i / 24;
    const lat = (1 - t) * (1 - t) * a.lat + 2 * (1 - t) * t * midLat + t * t * b.lat;
    const lng = (1 - t) * (1 - t) * a.lng + 2 * (1 - t) * t * midLng + t * t * b.lng;
    pts.push([lat, lng]);
  }
  return pts;
}

export function IranMap({ pickup, dropoff, driver, onMapClick, className = "" }: IranMapProps) {
  const containerRef = useRef<HTMLDivElement | null>(null);
  const mapRef = useRef<L.Map | null>(null);
  const layersRef = useRef<{
    pickup?: L.Marker;
    dropoff?: L.Marker;
    driver?: L.Marker;
    routeGlow?: L.Polyline;
    routeLine?: L.Polyline;
  }>({});

  useEffect(() => {
    if (!containerRef.current || mapRef.current) return;

    const map = L.map(containerRef.current, {
      center: [35.6997, 51.338],
      zoom: 12,
      minZoom: 5,
      maxZoom: 18,
      maxBounds: IRAN_BOUNDS,
      maxBoundsViscosity: 0.9,
      zoomControl: false,
      attributionControl: false,
    });

    // Clean CartoDB Dark Matter map (minimalist Uber-style dark roads, no noisy POI clutter)
    L.tileLayer("https://{s}.basemaps.cartocdn.com/dark_all/{z}/{x}/{y}{r}.png", {
      subdomains: "abcd",
      maxZoom: 19,
    }).addTo(map);

    if (onMapClick) {
      map.on("click", (e: L.LeafletMouseEvent) => {
        onMapClick({ lat: e.latlng.lat, lng: e.latlng.lng });
      });
    }

    mapRef.current = map;
    return () => {
      map.remove();
      mapRef.current = null;
    };
  }, []);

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

    const drawRoute = (coords: [number, number][]) => {
      if (cancelled) return;
      clear();

      // Uber-style pickup dot (circle) & dropoff square
      const pickupIcon = L.divIcon({
        className: "",
        iconSize: [18, 18],
        iconAnchor: [9, 9],
        html: `<div style="width:18px;height:18px;border-radius:9999px;background:#4ADE80;border:3px solid #151515;box-shadow:0 0 12px rgba(74,222,128,0.6);"></div>`,
      });
      const dropoffIcon = L.divIcon({
        className: "",
        iconSize: [16, 16],
        iconAnchor: [8, 8],
        html: `<div style="width:16px;height:16px;border-radius:3px;background:#F5F5F5;border:3px solid #151515;box-shadow:0 0 12px rgba(255,255,255,0.45);"></div>`,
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

      layersRef.current.pickup = L.marker([pickup.lat, pickup.lng], { icon: pickupIcon }).addTo(map);
      layersRef.current.dropoff = L.marker([dropoff.lat, dropoff.lng], { icon: dropoffIcon }).addTo(map);

      if (driver) {
        const driverIcon = L.divIcon({
          className: "",
          iconSize: [22, 22],
          iconAnchor: [11, 11],
          html: `<div style="width:22px;height:22px;border-radius:9999px;background:#F59E0B;border:3px solid #151515;box-shadow:0 0 14px rgba(245,158,11,0.7);"></div>`,
        });
        layersRef.current.driver = L.marker([driver.lat, driver.lng], { icon: driverIcon }).addTo(map);
      }

      const bounds = L.latLngBounds(coords);
      if (driver) bounds.extend([driver.lat, driver.lng]);
      map.fitBounds(bounds, { padding: [36, 36], maxZoom: 14 });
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
  }, [pickup.lat, pickup.lng, dropoff.lat, dropoff.lng, driver?.lat, driver?.lng]);

  return <div ref={containerRef} className={`w-full h-full bg-[#151515] ${className}`} />;
}
