export function BavooLogo({ size = 28, showWordmark = false }: { size?: number; showWordmark?: boolean }) {
  return (
    <div className="inline-flex items-center gap-2.5 select-none">
      <svg
        width={size}
        height={size}
        viewBox="0 0 36 36"
        fill="none"
        xmlns="http://www.w3.org/2000/svg"
        aria-label="Bavoo Taxi"
        className="shrink-0"
      >
        <rect width="36" height="36" rx="10" fill="#1C1C1C" stroke="rgba(255,255,255,0.14)" strokeWidth="1.2" />
        {/* Stylized route pin / forward motion B */}
        <path
          d="M11 10H19.5C22.5376 10 25 12.2386 25 15C25 16.75 24.02 18.29 22.55 19.15C24.33 19.93 25.5 21.62 25.5 23.6C25.5 26.58 23.04 29 20 29H11V10Z"
          stroke="#F5F5F5"
          strokeWidth="2.2"
          strokeLinejoin="round"
        />
        <path d="M11 19H20.5" stroke="#F5F5F5" strokeWidth="2.2" strokeLinecap="round" />
        <circle cx="25.5" cy="10.5" r="2.5" fill="#4ADE80" />
      </svg>
      {showWordmark && (
        <span className="font-semibold text-sm tracking-tight text-foreground">
          Bavoo <span className="text-muted-foreground font-normal">Taxi</span>
        </span>
      )}
    </div>
  );
}
