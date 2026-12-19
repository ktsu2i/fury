import type { ReactNode } from "react";
import { ago, short, title } from "../../lib/format";
import { LabelChip } from "./labels";
import { Priority } from "./Priority";
import { StatusMark } from "./status";
import type { Task } from "./tasks";

export function TaskRow({
  task: t,
  current,
  checkbox,
  onOpen,
}: {
  task: Task;
  current: boolean;
  checkbox?: ReactNode;
  onOpen: () => void;
}) {
  return (
    <div
      id={t.id}
      className={
        "flex items-center border-b border-line-soft pl-4 hover:bg-focus" +
        (current ? " bg-focus shadow-[inset_2px_0_0_var(--color-accent)]" : "")
      }
      aria-current={current}
    >
      {checkbox}
      <button
        type="button"
        onClick={onOpen}
        className="flex min-h-10 min-w-0 flex-1 cursor-pointer items-center gap-3 border-0 bg-transparent py-2.5 pr-5 pl-3 text-left text-[14.5px] text-ink shadow-none outline-none focus-visible:bg-active"
      >
        {!checkbox && (
          <span role="img" aria-label={title(t.status)} className="flex">
            <StatusMark status={t.status} size={14} />
          </span>
        )}
        <Priority value={t.priority} />
        {/* A fixed width keeps the titles aligned; long names wrap inside it. */}
        <span
          className="w-28 flex-none text-[13px] leading-5 wrap-break-word text-mute"
          title={t.repo}
        >
          {short(t.repo)}
        </span>
        <span className="w-[72px] flex-none font-mono text-[13px] text-mute">{t.id}</span>
        {/* Long titles wrap rather than hide their end. */}
        <span className="min-w-0 flex-1 leading-5 wrap-break-word">{t.title}</span>
        {/* Side by side, several labels squeeze the title into a narrow column. */}
        <span
          className={
            "flex flex-none gap-1.5 max-md:hidden" +
            ((t.labels?.length ?? 0) >= 3 ? " flex-col items-end gap-1" : "")
          }
        >
          {t.labels?.map((l) => (
            <LabelChip key={l} label={l} />
          ))}
        </span>
        <span className="w-24 flex-none text-right text-[13px] whitespace-nowrap text-mute max-sm:hidden">
          {ago(t.updated_at)}
        </span>
      </button>
    </div>
  );
}
