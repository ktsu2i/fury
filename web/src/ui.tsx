import type { ReactNode } from "react";
import { readable } from "./api";

/** Shared pieces of the fury design: chips, keys, priority and status marks. */

export const palette = ["#3e9bf2", "#a78bfa", "#2dd4bf", "#f5a524", "#ec4899", "#e4e4e7"];
const named: Record<string, string> = {
  bug: "#e5484d",
  test: "#3e9bf2",
  refactor: "#a78bfa",
  perf: "#f5a524",
  feature: "#3fb950",
  docs: "#2dd4bf",
  deps: "#8a8f98",
  security: "#ec4899",
};

/** A stable color for any name, so repos and labels keep theirs. */
export function hue(name: string) {
  let h = 0;
  for (const c of name) h = (h * 31 + c.charCodeAt(0)) >>> 0;
  return palette[h % palette.length]!;
}
export const labelColor = (label: string) =>
  named[label.split(":").at(-1)!] ?? hue(label);
export const short = (repo: string) => repo.split("/").at(-1)!;

const units: [Intl.RelativeTimeFormatUnit, number][] = [
  ["day", 86400],
  ["hour", 3600],
  ["minute", 60],
];
/** "5 min. ago", "yesterday"; empty when the time is unknown. */
export function ago(time: string | undefined, now = Date.now()) {
  const seconds = (new Date(time ?? "").getTime() - now) / 1000;
  if (Number.isNaN(seconds)) return "";
  const format = new Intl.RelativeTimeFormat("en", {
    numeric: "auto",
    style: "short",
  });
  for (const [unit, size] of units)
    if (Math.abs(seconds) >= size)
      return format.format(Math.round(seconds / size), unit);
  return "just now";
}
/** The Inbox's date groups: Today, Yesterday, This week, Earlier. */
export function day(time: string | undefined, now = new Date()) {
  const start = new Date(now).setHours(0, 0, 0, 0);
  const t = new Date(time ?? "").getTime();
  if (t >= start) return "Today";
  if (t >= start - 86400e3) return "Yesterday";
  if (t >= start - 6 * 86400e3) return "This week";
  return "Earlier";
}

export function Kbd({ children, dark }: { children: ReactNode; dark?: boolean }) {
  return (
    <kbd
      className={
        "inline-flex h-[18px] min-w-[18px] items-center justify-center rounded border px-1 font-sans text-[11px] font-medium leading-none " +
        (dark
          ? "border-bg/35 bg-transparent text-bg"
          : "border-edge bg-raised text-ink-soft")
      }
    >
      {children}
    </kbd>
  );
}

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
      className="inline-flex h-5 items-center gap-[5px] whitespace-nowrap rounded-full border border-edge-soft px-2 text-[11.5px] text-ink-soft"
      style={tone ? { color: tone, borderColor: tone + "66" } : undefined}
    >
      {color && <Dot color={color} />}
      {children}
    </span>
  );
}
export const LabelChip = ({ label }: { label: string }) => (
  <Chip color={labelColor(label)}>{label}</Chip>
);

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
          fill={i < on ? "#e4e4e7" : "#2e3035"}
        />
      ))}
    </svg>
  );
}

/**
 * Each status has its own color and shape, so it reads at a glance and
 * without color too: Inbox dashed, Todo hollow, In Progress half, In Review
 * three quarters, Done checked, Dismissed crossed.
 */
export const statusColor: Record<string, string> = {
  inbox: "#a78bfa",
  todo: "#d4d6da",
  in_progress: "#f5a524",
  in_review: "#3e9bf2",
  done: "#3fb950",
  // GitHub's red for closed issues and PRs.
  dismissed: "#f85149",
};
const tint = (color: string, amount: number) =>
  `color-mix(in srgb, ${color} ${amount}%, var(--color-panel))`;
/** Inline colors for something that shows a status: text, border, fill. */
export function statusTone(status: string) {
  const color = statusColor[status] ?? "#8a8f98";
  return { color, borderColor: tint(color, 45), backgroundColor: tint(color, 12) };
}
export function StatusMark({ status, size = 12 }: { status: string; size?: number }) {
  const color = statusColor[status] ?? "#8a8f98";
  const filled = status === "done" || status === "dismissed";
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 12 12"
      aria-hidden="true"
      className="flex-none"
    >
      <circle
        cx="6"
        cy="6"
        r="4.75"
        fill={filled ? color : "none"}
        stroke={color}
        strokeWidth="1.5"
        strokeDasharray={status === "inbox" ? "2 1.6" : undefined}
      />
      {status === "in_progress" && (
        <path d="M6 2.75a3.25 3.25 0 0 1 0 6.5z" fill={color} />
      )}
      {status === "in_review" && (
        <path d="M6 6V2.75A3.25 3.25 0 1 1 2.75 6z" fill={color} />
      )}
      {status === "done" && (
        <path
          d="M3.8 6.1l1.5 1.5 2.9-3"
          fill="none"
          stroke="var(--color-bg)"
          strokeWidth="1.4"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      )}
      {status === "dismissed" && (
        <path
          d="M4.3 4.3l3.4 3.4M7.7 4.3L4.3 7.7"
          stroke="var(--color-bg)"
          strokeWidth="1.4"
          strokeLinecap="round"
        />
      )}
    </svg>
  );
}
export const title = (s: string) =>
  readable(s).replace(/\b\w/g, (c) => c.toUpperCase());

/** Section heading inside a list: a sticky band with a count. */
export function Band({
  children,
  count,
  open,
  onToggle,
  tone,
}: {
  children: ReactNode;
  count: number;
  open?: boolean;
  onToggle?: () => void;
  /** A status color: the band's text, and a faint tint behind it. */
  tone?: string;
}) {
  const inner = (
    <>
      {children}
      <span className="font-normal text-mute">{count}</span>
    </>
  );
  return (
    <h3
      className="sticky top-0 z-[1] m-0 flex h-8 items-center gap-2 border-b border-line-soft bg-panel pr-5 pl-4 text-xs font-medium text-ink-soft"
      style={tone ? { color: tone, background: tint(tone, 8) } : undefined}
    >
      {onToggle ? (
        <button
          type="button"
          aria-expanded={open}
          onClick={onToggle}
          className="flex h-full flex-1 cursor-pointer items-center gap-2 border-0 bg-transparent p-0 text-left font-medium text-inherit"
        >
          {inner}
          <svg
            width="10"
            height="10"
            viewBox="0 0 10 10"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.5"
            strokeLinecap="round"
            aria-hidden="true"
            className={"text-mute" + (open ? " rotate-90" : "")}
          >
            <path d="M3.5 2l3 3-3 3" />
          </svg>
        </button>
      ) : (
        inner
      )}
    </h3>
  );
}

/**
 * One of the dropdowns above a list that narrows it: by repository, status,
 * priority or a label group. Empty means no narrowing, and a set filter is
 * outlined so it stands out from the rest.
 */
export function Filter({
  label,
  all,
  options,
  value,
  onChange,
}: {
  label: string;
  /** The choice that narrows nothing, e.g. "All repositories". */
  all: string;
  /** Values, or [value, text] pairs where the text differs. */
  options: (string | [string, string])[];
  value: string;
  onChange: (value: string) => void;
}) {
  return (
    <select
      aria-label={label}
      value={value}
      onChange={(e) => onChange(e.target.value)}
      className={
        css.field +
        " max-w-56 cursor-pointer pr-7" +
        (value ? " border-accent/60 text-ink-strong" : " text-ink-soft")
      }
    >
      <option value="">{all}</option>
      {options.map((o) => {
        const [v, text] = typeof o === "string" ? [o, o] : o;
        return (
          <option key={v} value={v}>
            {text}
          </option>
        );
      })}
    </select>
  );
}

/** Narrows a list to one repository; empty means all of them. */
export function RepoFilter({
  repos,
  value,
  onChange,
}: {
  repos: string[];
  value: string;
  onChange: (repo: string) => void;
}) {
  return (
    <Filter
      label="Repository"
      all="All repositories"
      options={repos}
      value={value}
      onChange={onChange}
    />
  );
}

export function Icon({ d }: { d: string }) {
  return (
    <svg
      width="16"
      height="16"
      viewBox="0 0 16 16"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.4"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className="flex-none"
    >
      <path d={d} />
    </svg>
  );
}
export const icons = {
  inbox:
    "M2.5 9.5h3l1 2h3l1-2h3M2.5 9.5l1.6-5.2a1 1 0 0 1 1-.8h5.8a1 1 0 0 1 1 .8l1.6 5.2V12a1.5 1.5 0 0 1-1.5 1.5H4A1.5 1.5 0 0 1 2.5 12z",
  tasks: "M3 4h10M3 8h10M3 12h6",
  pr: "M5 5v6M6.5 3.5a1.5 1.5 0 1 1-3 0a1.5 1.5 0 1 1 3 0M6.5 12.5a1.5 1.5 0 1 1-3 0a1.5 1.5 0 1 1 3 0M12.5 12.5a1.5 1.5 0 1 1-3 0a1.5 1.5 0 1 1 3 0M11 11V6a1.5 1.5 0 0 0-1.5-1.5H8",
  view: "M3 4h10l-4 4.5V12l-2 1V8.5z",
  search: "M7 12A5 5 0 1 0 7 2a5 5 0 0 0 0 10zM14 14l-3.5-3.5",
  plus: "M8 3v10M3 8h10",
  ok: "M3 8.5l3 3 7-7",
  fail: "M4 4l8 8M12 4l-8 8",
  running: "M8 14A6 6 0 1 0 8 2a6 6 0 0 0 0 12zM8 5v3l2 1.5",
  none: "M4 8h8",
};

/** Shared class names, so buttons and rows match across screens. */
export const css = {
  btn: "inline-flex h-8 cursor-pointer items-center gap-2 rounded-[7px] px-3 text-[13px] font-medium whitespace-nowrap disabled:cursor-default disabled:opacity-50",
  primary: "border-0 bg-accent text-bg hover:bg-white",
  ghost: "border border-edge bg-transparent text-ink hover:bg-raised",
  quiet: "border border-[#232427] bg-transparent text-ink-soft hover:bg-raised",
  field:
    "h-7 min-w-0 rounded-md border border-edge-soft bg-panel px-2.5 text-[12.5px] text-ink",
  list: "relative flex min-h-0 min-w-0 flex-col border-line max-lg:h-[60vh] max-lg:flex-none lg:border-r lg:last:col-span-2",
  detail: "flex min-h-0 min-w-0 flex-col max-lg:flex-none max-lg:border-t max-lg:border-line",
  body: "flex flex-1 flex-col gap-5 overflow-auto px-6 pt-[22px] pb-6",
  row: "flex h-10 w-full min-w-0 cursor-pointer items-center gap-3 border-0 border-b border-line-soft bg-transparent pr-5 pl-4 text-left text-[13.5px] text-ink hover:bg-focus aria-[current=true]:bg-focus aria-[current=true]:shadow-[inset_2px_0_0_var(--color-accent)]",
  h1: "m-0 text-sm font-semibold text-ink-strong",
  h2: "m-0 text-xl leading-[1.35] font-semibold text-ink-strong",
  empty: "m-0 px-3 py-12 text-center text-[13px] text-mute",
  bar: "flex h-12 flex-none items-center gap-2.5 border-b border-line px-5",
  filters: "flex min-h-11 flex-none flex-wrap items-center gap-2.5 border-b border-line px-5 py-2",
  foot: "flex flex-none flex-wrap items-center gap-2 border-t border-line px-6 py-3",
  grid: "grid grid-cols-[96px_minmax(0,1fr)] items-center gap-y-2.5 text-[13px]",
  key: "text-mute",
};
