const bars = { high: 3, medium: 2, low: 1 } as Record<string, number>;

export function Priority({ value }: { value: string }) {
  const on = bars[value] ?? 0;
  return (
    <svg
      width="14"
      height="12"
      viewBox="0 0 14 12"
      role="img"
      aria-label={"Priority " + value}
      className="flex-none"
    >
      {[0, 1, 2].map((i) => (
        <rect
          key={i}
          x={1 + i * 4.5}
          y={7 - i * 3}
          width="3"
          height={4 + i * 3}
          rx="1"
          fill={i < on ? "var(--color-accent)" : "var(--color-edge)"}
        />
      ))}
    </svg>
  );
}
