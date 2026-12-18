import type { ReactNode } from "react";
import { tint } from "../lib/color";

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
