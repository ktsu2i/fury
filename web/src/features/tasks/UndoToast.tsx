import { useEffect } from "react";
import { title } from "../../lib/format";
import { isUndo } from "../../lib/keys";
import { css } from "../../ui/css";
import { Kbd } from "../../ui/Kbd";

/** before holds each changed task's previous status; empty once undone or expired. */
export type Change = { seq: number; status: string; before: Record<string, string> };

export function UndoToast({
  change,
  busy,
  onUndo,
  onExpire,
}: {
  change: Change;
  busy: boolean;
  onUndo: () => void;
  onExpire: () => void;
}) {
  useEffect(() => {
    function key(e: KeyboardEvent) {
      if (!isUndo(e)) return;
      e.preventDefault();
      onUndo();
    }
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  });
  const ids = Object.keys(change.before);
  return (
    <div
      role="status"
      className="group absolute bottom-5 left-1/2 flex w-max max-w-[calc(100%-24px)] -translate-x-1/2 items-center gap-3 overflow-hidden rounded-[10px] border border-edge bg-raised py-1.5 pr-1.5 pl-3.5 text-[14px] whitespace-nowrap shadow-[0_8px_24px_var(--color-shadow)]"
    >
      <span className="min-w-0 truncate">
        {ids.length === 1 ? ids[0] : ids.length + " tasks"} moved to {title(change.status)}
      </span>
      <button type="button" disabled={busy} className={css.btn + " " + css.ghost} onClick={onUndo}>
        Undo <Kbd>⌘Z</Kbd>
      </button>
      <span
        aria-hidden="true"
        data-testid="countdown"
        className="absolute bottom-0 left-0 h-0.5 w-full origin-left animate-countdown bg-faint group-hover:[animation-play-state:paused]"
        onAnimationEnd={onExpire}
      />
    </div>
  );
}
