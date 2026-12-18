import { css } from "../../ui/css";
import { Kbd } from "../../ui/Kbd";
import { StatusSelect } from "./status";

/** The Inbox's bar for the selected tasks: accept, dismiss or set a status. */
export function SelectionBar({
  count,
  busy,
  onStatus,
  onClear,
}: {
  count: number;
  busy: boolean;
  onStatus: (status: string) => void;
  onClear: () => void;
}) {
  return (
    <div
      role="toolbar"
      aria-label="Selection"
      className="absolute bottom-5 left-1/2 flex w-max max-w-[calc(100%-24px)] -translate-x-1/2 flex-wrap items-center gap-2 rounded-[10px] border border-edge bg-raised py-1.5 pr-1.5 pl-3.5 text-[13px] whitespace-nowrap shadow-[0_8px_24px_rgba(0,0,0,.45)]"
    >
      <span>{count} selected</span>
      <span aria-hidden="true" className="mx-1 h-[18px] w-px bg-edge" />
      <button
        type="button"
        disabled={busy}
        className={css.btn + " " + css.primary}
        onClick={() => onStatus("todo")}
      >
        Accept <Kbd dark>A</Kbd>
      </button>
      <button
        type="button"
        disabled={busy}
        className={css.btn + " " + css.ghost}
        onClick={() => onStatus("dismissed")}
      >
        Dismiss <Kbd>X</Kbd>
      </button>
      <StatusSelect onChange={onStatus} />
      <button
        type="button"
        className={css.btn + " border-0 bg-transparent text-mute hover:text-ink"}
        onClick={onClear}
      >
        Clear <Kbd>Esc</Kbd>
      </button>
    </div>
  );
}
