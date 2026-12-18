import type { ReactNode } from "react";
import type { Task } from "../../lib/api";
import { ago, shortRepo } from "../../lib/format";
import { LabelChip, PriorityBars } from "../../components/ui";

/** One 40px task row. checkbox and extra are optional slots. */
export function TaskRow(p: {
  task: Task;
  levels: string[];
  focused: boolean;
  checked?: boolean;
  onClick: () => void;
  onCheck?: () => void;
  extra?: ReactNode;
  showUnread?: boolean;
}) {
  const t = p.task;
  const unseen = p.showUnread && t.unseen;
  return (
    <div
      onClick={p.onClick}
      aria-current={p.focused ? "true" : undefined}
      className={
        "flex h-10 cursor-default items-center gap-3 border-b border-line-soft pr-5 pl-4 text-[13.5px] text-ink " +
        (p.focused ? "bg-focus shadow-[inset_2px_0_0_#E4E4E7]" : p.checked ? "bg-[#18181B]" : "hover:bg-[#141517]")
      }
    >
      {p.onCheck && (
        <button
          type="button"
          role="checkbox"
          aria-checked={!!p.checked}
          aria-label={`Select ${t.id}`}
          onClick={(e) => {
            e.stopPropagation();
            p.onCheck!();
          }}
          className={
            "flex size-3.5 flex-none cursor-pointer items-center justify-center rounded border p-0 " +
            (p.checked ? "border-accent bg-accent" : "border-[#3A3C42] bg-transparent")
          }
        >
          {p.checked && (
            <svg width="10" height="10" viewBox="0 0 10 10" fill="none" stroke="#0F1011" strokeWidth="1.8" strokeLinecap="round" aria-hidden>
              <path d="M2 5.2l2 2 4-4.4" />
            </svg>
          )}
        </button>
      )}
      {p.showUnread && <span aria-label={unseen ? "Unseen" : undefined} className="size-1.5 flex-none rounded-full" style={{ background: unseen ? "#E4E4E7" : "transparent" }} />}
      <PriorityBars priority={t.priority} levels={p.levels} />
      <span className="w-[68px] flex-none font-mono text-xs text-mute">{t.id}</span>
      <span className="min-w-0 flex-1 truncate" style={{ fontWeight: unseen ? 500 : 400 }}>
        {t.title}
      </span>
      {p.extra}
      <span className="hidden flex-none gap-1.5 lg:flex">
        {t.labels.slice(0, 2).map((l) => (
          <LabelChip key={l} label={l} />
        ))}
      </span>
      <span className="w-12 flex-none truncate text-xs text-mute">{shortRepo(t.repository)}</span>
      <span className="w-[52px] flex-none text-right text-xs text-mute">{ago(t.created_at)}</span>
    </div>
  );
}
