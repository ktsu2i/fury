import type { ReactNode } from "react";

export function Dot({ color, size = 6 }: { color: string; size?: number }) {
  return (
    <span
      aria-hidden="true"
      className="flex-none rounded-full"
      style={{ width: size, height: size, background: color }}
    />
  );
}

export function Chip({
  children,
  color,
  tone,
}: {
  children: ReactNode;
  color?: string;
  tone?: string;
}) {
  return (
    <span
      className="inline-flex h-[22px] items-center gap-[5px] whitespace-nowrap rounded-full border border-edge-soft px-2 text-[12.5px] text-ink-soft"
      style={
        tone
          ? { color: tone, borderColor: `color-mix(in srgb, ${tone} 40%, transparent)` }
          : undefined
      }
    >
      {color && <Dot color={color} />}
      {children}
    </span>
  );
}
