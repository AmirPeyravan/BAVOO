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

export function IranMap({ pickup, dropoff, driver, onMapClick, className = "" }: IranMapProps) {
  const containerRef = useRef<HTMLDivElement | null>(null);
  const mapRef = useRef<L.Map | null>(null);
  const markersRef = useRef<{
    pickup?: L.CircleMarker;
    dropoff?: L.CircleMarker;
    driver?: L.CircleMarker;
    route?: L.Polyline;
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

    L.tileLayer("https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png", {
      className: "bavoo-dark-osm-tiles",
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

    markersRef.current.pickup?.remove();
    markersRef.current.dropoff?.remove();
    markersRef.current.driver?.remove();
    markersRef.current.route?.remove();

    markersRef.current.pickup = L.circleMarker([pickup.lat, pickup.lng], {
      radius: 8,
      color: "#151515",
      weight: 2,
      fillColor: "#22c55e",
      fillOpacity: 1,
    })
      .bindTooltip("Pickup")
      .addTo(map);

    markersRef.current.dropoff = L.circleMarker([dropoff.lat, dropoff.lng], {
      radius: 8,
      color: "#151515",
      weight: 2,
      fillColor: "#38bdf8",
      fillOpacity: 1,
    })
      .bindTooltip("Drop-off")
      .addTo(map);

    markersRef.current.route = L.polyline(
      [
        [pickup.lat, pickup.lng],
        [dropoff.lat, dropoff.lng],
      ],
      { color: "#38bdf8", weight: 3, dashArray: "6 6", opacity: 0.8 }
    ).addTo(map);

    if (driver) {
      markersRef.current.driver = L.circleMarker([driver.lat, driver.lng], {
        radius: 9,
        color: "#ffffff",
        weight: 2,
        fillColor: "#f59e0b",
        fillOpacity: 1,
      })
        .bindTooltip("Driver")
        .addTo(map);
    }

    const pts: L.LatLngExpression[] = [
      [pickup.lat, pickup.lng],
      [dropoff.lat, dropoff.lng],
    ];
    if (driver) pts.push([driver.lat, driver.lng]);
    map.fitBounds(L.latLngBounds(pts), { padding: [28, 28], maxZoom: 13 });
  }, [pickup.lat, pickup.lng, dropoff.lat, dropoff.lng, driver?.lat, driver?.lng]);

  return <div ref={containerRef} className={`w-full h-full bg-[#151515] ${className}`} />;
}
