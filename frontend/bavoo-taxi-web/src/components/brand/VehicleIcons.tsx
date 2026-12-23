export function VehicleIcon({ code, className = "w-14 h-9" }: { code: string; className?: string }) {
  const accent = code === "eco" ? "#4ADE80" : code === "comfort" ? "#38BDF8" : code === "xl" ? "#F59E0B" : "#E5E5E5";
  const isXL = code === "xl";
  return (
    <svg viewBox="0 0 64 36" fill="none" className={className} aria-hidden="true">
      {/* Ground shadow */}
      <ellipse cx="32" cy="31" rx="24" ry="2.5" fill="rgba(0,0,0,0.45)" />
      {/* Body */}
      {isXL ? (
        <path
          d="M10 24L13 13C14 10.5 16.5 9 20 9H44C47.5 9 50 11 52 15L55 24C55.5 25.5 54.5 27 52.5 27H12C10 27 9.5 25.5 10 24Z"
          fill="#2A2A2E"
          stroke={accent}
          strokeWidth="1.5"
        />
      ) : (
        <path
          d="M9 24L14 15C16 11.5 19.5 10 24 10H39C43 10 46 11.5 48.5 15L55 24C55.5 25.5 54.5 27 52.5 27H11.5C9.5 27 8.5 25.5 9 24Z"
          fill="#2A2A2E"
          stroke={accent}
          strokeWidth="1.5"
        />
      )}
      {/* Windows */}
      <path
        d="M17 16L20.5 12H38.5L43 16H17Z"
        fill="#151518"
        stroke="rgba(255,255,255,0.18)"
        strokeWidth="1"
      />
      {/* Wheels */}
      <circle cx="19" cy="27" r="4" fill="#111113" stroke="#A1A1AA" strokeWidth="1.5" />
      <circle cx="45" cy="27" r="4" fill="#111113" stroke="#A1A1AA" strokeWidth="1.5" />
      {/* Headlight */}
      <rect x="51" y="20" width="3" height="2" rx="1" fill={accent} />
    </svg>
  );
}
