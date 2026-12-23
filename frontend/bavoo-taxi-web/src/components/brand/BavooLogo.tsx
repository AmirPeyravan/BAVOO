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
        <rect width="36" height="36" rx="10" fill="#18181B" stroke="rgba(255,255,255,0.14)" strokeWidth="1.2" />
        {/* Dual forward-motion route chevrons + origin/destination beacon */}
        <path
          d="M9 24.5C9 17.5 14 12.5 21 12.5H26"
          stroke="#F5F5F5"
          strokeWidth="2.4"
          strokeLinecap="round"
        />
        <path
          d="M15 24.5C15 20.5 17.5 18 21.5 18H26"
          stroke="rgba(245,245,245,0.45)"
          strokeWidth="2.2"
          strokeLinecap="round"
        />
        <circle cx="26" cy="12.5" r="2.75" fill="#4ADE80" />
        <circle cx="9" cy="24.5" r="2" fill="#F5F5F5" />
      </svg>
      {showWordmark && (
        <span className="font-semibold text-sm tracking-tight text-foreground">
          Bavoo <span className="text-muted-foreground font-normal">Taxi</span>
        </span>
      )}
    </div>
  );
}
