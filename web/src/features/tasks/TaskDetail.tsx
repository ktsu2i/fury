import { useQuery } from "@tanstack/react-query";
import type { ReactNode } from "react";
import { api, keys, type Task } from "../../lib/api";
import { ago, shortRepo } from "../../lib/format";
import { Chip, LabelChip, PriorityBars } from "../../components/ui";
import { Markdown } from "./Markdown";
import { useTaskActions } from "./actions";

const statusLabel: Record<string, string> = {
  inbox: "Inbox",
  todo: "Todo",
  "in-progress": "In Progress",
  "in-review": "In Review",
  done: "Done",
  dismissed: "Dismissed",
};

export function StatusIcon({ status }: { status: string }) {
  switch (status) {
    case "inbox":
      return <span aria-hidden className="size-2.5 rounded-full border-[1.5px] border-dashed border-mute" />;
    case "in-progress":
      return (
        <svg width="12" height="12" viewBox="0 0 12 12" aria-hidden>
          <circle cx="6" cy="6" r="4.5" fill="none" stroke="#F5A524" strokeWidth="1.5" />
          <path d="M6 1.5a4.5 4.5 0 0 1 0 9z" fill="#F5A524" />
        </svg>
      );
    default: {
      const c = { todo: "#B4B8BF", "in-review": "#3E9BF2", done: "#3FB950", dismissed: "#8A8F98" }[status] ?? "#8A8F98";
      return (
        <svg width="12" height="12" viewBox="0 0 12 12" aria-hidden>
          <circle
            cx="6"
            cy="6"
            r="4.5"
            fill={status === "done" ? c : "none"}
            stroke={c}
            strokeWidth="1.5"
            strokeDasharray={status === "dismissed" ? "2 2" : undefined}
          />
        </svg>
      );
    }
  }
}

export const groupStyle: Record<string, { label: string; color: string; border: string }> = {
  ready_to_merge: { label: "Ready to merge", color: "#3FB950", border: "#1F4A2A" },
  needs_my_review: { label: "Needs my review", color: "#3E9BF2", border: "#1D3A5C" },
  needs_fixes: { label: "Needs fixes", color: "#F5A524", border: "#4D3A14" },
  waiting_for_ci: { label: "Waiting for CI", color: "#B4B8BF", border: "#2A2C30" },
  draft: { label: "Draft", color: "#8A8F98", border: "#2A2C30" },
  merged: { label: "Merged", color: "#A78BFA", border: "#3B2F5C" },
  closed: { label: "Closed", color: "#8A8F98", border: "#2A2C30" },
};

function Prop({ name, children }: { name: string; children: ReactNode }) {
  return (
    <>
      <span className="text-mute">{name}</span>
      <span className="flex min-w-0 flex-wrap items-center gap-2">{children}</span>
    </>
  );
}

/** The right pane: one task in full. footer holds the screen's actions. */
export function TaskDetail({ id, levels, footer, banner }: { id: string; levels: string[]; footer: ReactNode; banner?: (t: Task) => ReactNode }) {
  const { data: t, error } = useQuery({ queryKey: keys.task(id), queryFn: () => api.task(id) });
  const { checklist } = useTaskActions();
  if (error) return <aside className="flex-1 p-6 text-mute">{error.message}</aside>;
  if (!t) return <aside aria-busy className="max-w-[520px] min-w-0 flex-[1_1_460px]" />;

  return (
    <aside aria-label={`${t.id} details`} className="flex max-w-[520px] min-w-0 flex-[1_1_460px] flex-col bg-bg">
      <div className="flex h-12 flex-none items-center gap-2 border-b border-line px-6 text-[12.5px] text-mute">
        <span className="font-mono">{t.id}</span>
        <span>·</span>
        <span>{shortRepo(t.repository)}</span>
        <span className="flex-1" />
        <span>
          Filed {ago(t.created_at)}
          {t.unseen ? " · Unseen" : ""}
        </span>
      </div>
      <div className="flex min-h-0 flex-1 flex-col gap-5 overflow-auto px-6 pt-[22px] pb-6">
        <div className="flex flex-col gap-2.5">
          {t.stalled && (
            <span className="self-start">
              <Chip color="#E5484D" border="#4D1F21">
                Stalled
              </Chip>
            </span>
          )}
          <h2 className="m-0 text-xl leading-[1.35] font-semibold text-ink-strong">{t.title}</h2>
        </div>
        <div className="grid grid-cols-[96px_minmax(0,1fr)] items-center gap-y-2.5 text-[13px]">
          <Prop name="Status">
            <StatusIcon status={t.status} />
            {statusLabel[t.status] ?? t.status}
          </Prop>
          <Prop name="Priority">
            <PriorityBars priority={t.priority} levels={levels} />
            {t.priority}
          </Prop>
          <Prop name="Labels">{t.labels.length ? t.labels.map((l) => <LabelChip key={l} label={l} />) : <span className="text-mute">None</span>}</Prop>
          <Prop name="Repository">{t.repository}</Prop>
          {(t.status === "in-progress" || t.status === "in-review" || t.status === "done" || (t.pull_requests?.length ?? 0) > 0) && (
            <Prop name="PR">
              {t.pull_requests?.length ? (
                t.pull_requests.map((p) => (
                  <a key={p.number} href={p.url} target="_blank" rel="noreferrer" className="flex items-center gap-2 no-underline">
                    <span className="font-mono text-ink-soft">#{p.number}</span>
                    {p.group && groupStyle[p.group] && (
                      <Chip color={groupStyle[p.group]!.color} border={groupStyle[p.group]!.border}>
                        {groupStyle[p.group]!.label}
                      </Chip>
                    )}
                  </a>
                ))
              ) : (
                <span className="text-mute">None yet</span>
              )}
            </Prop>
          )}
        </div>
        {banner?.(t)}
        {t.run && (
          <>
            <div className="h-px bg-line" />
            <div className="flex flex-col gap-2">
              <div className="text-xs font-medium text-mute">Run</div>
              <div className="flex items-center gap-2.5 rounded-lg border border-line bg-panel px-3 py-2.5 text-[13px]">
                <span
                  aria-hidden
                  className="size-1.5 flex-none rounded-full"
                  style={{ background: t.run.state === "running" && !t.run.expired ? "#3FB950" : t.stalled ? "#E5484D" : "#8A8F98" }}
                />
                <span className="w-[76px] flex-none font-mono text-xs text-ink-soft">#{t.run.id}</span>
                <span className="min-w-0 flex-1 truncate text-ink-body">
                  {t.run.agent} · started {ago(t.run.started_at)} · {t.run.state}
                  {t.run.expired ? " (lease expired)" : ""}
                </span>
                {t.run.session_url && (
                  <a href={t.run.session_url} target="_blank" rel="noreferrer" className="text-xs no-underline">
                    Session
                  </a>
                )}
              </div>
            </div>
          </>
        )}
        {t.body.trim() && (
          <>
            <div className="h-px bg-line" />
            <Markdown text={t.body} onToggle={(index, checked) => checklist.mutate({ id: t.id, index, checked })} />
          </>
        )}
        {t.notes && t.notes.length > 0 && (
          <>
            <div className="h-px bg-line" />
            <div className="flex flex-col gap-2.5">
              <div className="text-xs font-medium text-mute">Notes {t.notes.length}</div>
              {t.notes.map((n) => (
                <div key={n.id} className="flex flex-col gap-1.5 rounded-lg border border-line bg-panel px-3.5 py-3 text-[13px] leading-[1.65] text-ink-body">
                  <div className="text-xs text-mute">
                    {ago(n.created_at)}
                    {n.author ? ` · ${n.author}` : ""}
                  </div>
                  <div className="whitespace-pre-wrap">{n.body}</div>
                </div>
              ))}
            </div>
          </>
        )}
      </div>
      <div className="flex flex-none flex-wrap items-center gap-2 border-t border-line px-6 py-3">{footer}</div>
    </aside>
  );
}
