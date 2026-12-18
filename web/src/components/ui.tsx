import type { ReactNode } from "react";
import { labelColor } from "../lib/format";

export function Logo({ size = 24 }: { size?: number }) {
  return (
    <svg viewBox="100 100 824 824" width={size} height={size} role="img" aria-label="fury logo" className="block flex-none">
      <defs>
        <linearGradient id="fury-logo-g" x1="300" y1="240" x2="724" y2="800" gradientUnits="userSpaceOnUse">
          <stop offset="0" stopColor="#F4F4F5" />
          <stop offset="1" stopColor="#71717A" />
        </linearGradient>
      </defs>
      <path
        d="M100 285 C100 150 150 100 285 100 H739 C874 100 924 150 924 285 V739 C924 874 874 924 739 924 H285 C150 924 100 874 100 739 Z"
        fill="#18181B"
        stroke="#2E3035"
        strokeWidth="16"
      />
      <path d="M416.8 265 H696.8 L676 369 H500 L481.2 463 H609.2 L588.4 567 H460.4 L422 759 H318 Z" fill="url(#fury-logo-g)" />
    </svg>
  );
}

export function Kbd({ children, inverted = false }: { children: ReactNode; inverted?: boolean }) {
  return (
    <span
      className={
        "inline-flex h-[18px] min-w-[18px] items-center justify-center rounded border px-1 text-[11px] leading-none font-medium " +
        (inverted ? "border-black/35 bg-transparent text-bg" : "border-edge bg-[#18191C] text-[#A0A5AD]")
      }
    >
      {children}
    </span>
  );
}

export function Chip({ children, color, border, dot }: { children: ReactNode; color?: string; border?: string; dot?: string }) {
  return (
    <span
      className="inline-flex h-5 items-center gap-[5px] rounded-full border px-2 text-[11.5px] whitespace-nowrap"
      style={{ color: color ?? "#B4B8BF", borderColor: border ?? "#2A2C30" }}
    >
      {dot && <span aria-hidden className="size-1.5 rounded-full" style={{ background: dot }} />}
      {children}
    </span>
  );
}

export function LabelChip({ label }: { label: string }) {
  return <Chip dot={labelColor(label)}>{label}</Chip>;
}

const ON = "#E4E4E7";
const OFF = "#2E3035";

/** Signal-bar priority icon. levels lists the configured priorities, highest first. */
export function PriorityBars({ priority, levels }: { priority: string; levels: string[] }) {
  const n = levels.length || 3;
  const rank = Math.max(0, levels.indexOf(priority));
  // Highest priority lights all three bars, lowest lights one.
  const lit = n <= 1 ? 3 : Math.round(3 - (rank * 2) / (n - 1));
  const fill = (i: number) => (i < lit ? ON : OFF);
  return (
    <svg width="14" height="12" viewBox="0 0 14 12" role="img" aria-label={`priority ${priority}`} className="flex-none">
      <rect x="1" y="7" width="3" height="4" rx="1" fill={fill(0)} />
      <rect x="5.5" y="4" width="3" height="7" rx="1" fill={fill(1)} />
      <rect x="10" y="1" width="3" height="10" rx="1" fill={fill(2)} />
    </svg>
  );
}

export const icons = {
  inbox:
    "M2.5 9.5h3l1 2h3l1-2h3M2.5 9.5l1.6-5.2a1 1 0 0 1 1-.8h5.8a1 1 0 0 1 1 .8l1.6 5.2V12a1.5 1.5 0 0 1-1.5 1.5H4A1.5 1.5 0 0 1 2.5 12z",
  queue: "M3 4h10M3 8h10M3 12h6",
  pr: "M5 5v6M6.5 3.5a1.5 1.5 0 1 1-3 0a1.5 1.5 0 1 1 3 0M6.5 12.5a1.5 1.5 0 1 1-3 0a1.5 1.5 0 1 1 3 0M12.5 12.5a1.5 1.5 0 1 1-3 0a1.5 1.5 0 1 1 3 0M11 11V6a1.5 1.5 0 0 0-1.5-1.5H8",
  filter: "M3 4h10l-4 4.5V12l-2 1V8.5z",
  search: "M7 12A5 5 0 1 0 7 2a5 5 0 0 0 0 10zM14 14l-3.5-3.5",
  sync: "M13.5 8a5.5 5.5 0 0 1-9.9 3.3M2.5 8a5.5 5.5 0 0 1 9.9-3.3M12.5 2v3h-3M3.5 14v-3h3",
};

export function Icon({ d, size = 16, className }: { d: string; size?: number; className?: string }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 16 16"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.4"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden
      className={className}
    >
      <path d={d} />
    </svg>
  );
}

type BtnProps = {
  children: ReactNode;
  onClick?: () => void;
  kind?: "primary" | "outline" | "ghost";
  disabled?: boolean;
  title?: string;
};

export function Button({ children, onClick, kind = "outline", disabled, title }: BtnProps) {
  const cls = {
    primary: "border-0 bg-accent text-bg hover:bg-white",
    outline: "border border-edge bg-transparent text-ink hover:bg-raised",
    ghost: "border-0 bg-transparent text-mute hover:text-ink",
  }[kind];
  return (
    <button
      type="button"
      title={title}
      disabled={disabled}
      onClick={onClick}
      className={`inline-flex h-8 cursor-pointer items-center gap-2 rounded-[7px] px-3 text-[13px] font-medium disabled:cursor-default disabled:opacity-50 ${cls}`}
    >
      {children}
    </button>
  );
}

/** Pane header: 48px bar with a hairline below. */
export function PaneHeader({ children }: { children: ReactNode }) {
  return <header className="flex h-12 flex-none items-center gap-2.5 border-b border-line px-5">{children}</header>;
}

export function GroupHeader({ children, count, dot, onClick }: { children: ReactNode; count?: number; dot?: ReactNode; onClick?: () => void }) {
  const inner = (
    <>
      {typeof dot === "string" ? <span aria-hidden className="size-2 rounded-full" style={{ background: dot }} /> : dot}
      {children}
      {count !== undefined && <span className="font-normal text-mute">{count}</span>}
    </>
  );
  const cls = "flex h-8 w-full items-center gap-2 border-0 border-b border-solid border-line-soft bg-panel pr-5 pl-4 text-left text-xs font-medium text-ink-soft";
  return onClick ? (
    <button type="button" onClick={onClick} className={cls + " cursor-pointer hover:text-ink"}>
      {inner}
    </button>
  ) : (
    <div className={cls}>{inner}</div>
  );
}

export function Empty({ children }: { children: ReactNode }) {
  return <div className="px-5 py-10 text-center text-[13px] text-mute">{children}</div>;
}
