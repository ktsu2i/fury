const ci = {
  success: { color: "#3FB950", d: "M3 8.5l3 3 7-7", label: "CI passed" },
  failure: { color: "#E5484D", d: "M4 4l8 8M12 4l-8 8", label: "CI failed" },
  pending: { color: "#F5A524", d: "M8 14A6 6 0 1 0 8 2a6 6 0 0 0 0 12zM8 5v3l2 1.5", label: "CI running" },
  none: { color: "#8A8F98", d: "M4 8h8", label: "No CI" },
} as const;

export function ciInfo(state: string) {
  return ci[state as keyof typeof ci] ?? ci.none;
}

export function CIIcon({ state, decorative = false }: { state: string; decorative?: boolean }) {
  const c = ciInfo(state);
  return (
    <svg
      width="14"
      height="14"
      viewBox="0 0 16 16"
      fill="none"
      stroke={c.color}
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      role={decorative ? undefined : "img"}
      aria-hidden={decorative || undefined}
      aria-label={decorative ? undefined : c.label}
      className="flex-none"
    >
      <path d={c.d} />
    </svg>
  );
}
