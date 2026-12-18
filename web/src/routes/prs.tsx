import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useMemo } from "react";
import { api, keys, type PullRequest } from "../lib/api";
import { ago, shortRepo } from "../lib/format";
import { useKeys } from "../lib/keyboard";
import { GroupedList, type Group } from "../components/GroupedList";
import { Button, Chip, Empty, Icon, icons, Kbd, PaneHeader } from "../components/ui";
import { toast } from "../components/Toast";
import { groupStyle } from "../features/tasks/TaskDetail";
import { CIIcon } from "../features/prs/ci";

type Search = { repo?: string; sel?: string };

export const Route = createFileRoute("/prs")({
  validateSearch: (s: Record<string, unknown>): Search => ({
    repo: typeof s.repo === "string" && s.repo ? s.repo : undefined,
    sel: typeof s.sel === "string" && s.sel ? s.sel : undefined,
  }),
  component: PullRequests,
});

const order = ["ready_to_merge", "needs_my_review", "needs_fixes", "waiting_for_ci", "draft"];
const notes: Record<string, string> = { needs_fixes: "· CI failed, changes requested or conflicts" };
const prKey = (p: PullRequest) => `${p.repository}#${p.number}`;

function PullRequests() {
  const search = Route.useSearch();
  const navigate = useNavigate({ from: "/prs" });
  const qc = useQueryClient();
  const { data: prs = [], isPending, error } = useQuery({ queryKey: keys.prs(search.repo), queryFn: () => api.prs(search.repo) });

  const groups = useMemo(
    (): Group<PullRequest>[] =>
      order.map((g) => ({
        key: g,
        label: groupStyle[g]!.label + (notes[g] ? ` ${notes[g]}` : ""),
        dot: groupStyle[g]!.color,
        items: prs.filter((p) => p.group === g),
      })),
    [prs],
  );
  const ordered = useMemo(() => groups.flatMap((g) => g.items), [groups]);
  const focused = ordered.find((p) => prKey(p) === search.sel) ?? ordered[0];
  const index = focused ? ordered.indexOf(focused) : -1;
  const setSel = (p?: PullRequest) => void navigate({ search: (s) => ({ ...s, sel: p ? prKey(p) : undefined }), replace: true });

  const sync = useMutation({
    mutationFn: () => api.sync(search.repo),
    onSuccess: (rs) => toast(`Synced ${rs.reduce((n, r) => n + r.prs, 0)} pull request(s)`),
    onError: (e) => toast(e.message, { error: true }),
    onSettled: () => void qc.invalidateQueries({ queryKey: keys.all }),
  });
  const openTask = () => {
    const id = focused?.tasks[0];
    if (id) void navigate({ to: "/tasks", search: { repo: search.repo, sel: id } });
  };

  useKeys({
    j: () => setSel(ordered[Math.min(ordered.length - 1, index + 1)]),
    ArrowDown: () => setSel(ordered[Math.min(ordered.length - 1, index + 1)]),
    k: () => setSel(ordered[Math.max(0, index - 1)]),
    ArrowUp: () => setSel(ordered[Math.max(0, index - 1)]),
    o: () => focused && window.open(focused.url, "_blank", "noopener"),
    t: openTask,
    r: () => !sync.isPending && sync.mutate(),
  });

  return (
    <>
      <section aria-label="Pull requests" className="flex min-w-0 flex-[999_1_520px] flex-col border-r border-line">
        <PaneHeader>
          <h1 className="m-0 text-sm font-semibold text-ink-strong">Pull Requests</h1>
          <span className="text-[13px] text-mute">{prs.length}</span>
          <span className="flex-1" />
          <Button onClick={() => sync.mutate()} disabled={sync.isPending} title="Sync with GitHub now">
            <Icon d={icons.sync} size={14} className={sync.isPending ? "animate-spin" : undefined} />
            {sync.isPending ? "Syncing…" : "Sync"} <Kbd>R</Kbd>
          </Button>
        </PaneHeader>
        {error ? (
          <Empty>{error.message}</Empty>
        ) : (
          <GroupedList
            label="Pull Requests"
            groups={groups}
            getId={prKey}
            focusedId={focused && prKey(focused)}
            empty={<Empty>{isPending ? "Loading…" : "No open pull requests. Press R to sync."}</Empty>}
            renderRow={(p) => (
              <div
                onClick={() => setSel(p)}
                aria-current={p === focused ? "true" : undefined}
                className={
                  "flex h-10 items-center gap-3 border-b border-line-soft pr-5 pl-4 text-[13.5px] " +
                  (p === focused ? "bg-focus shadow-[inset_2px_0_0_#E4E4E7]" : "hover:bg-[#141517]")
                }
              >
                <span className="w-11 flex-none font-mono text-xs text-mute">#{p.number}</span>
                <span className="min-w-0 flex-1 truncate">{p.title}</span>
                <span className="flex-none font-mono text-xs text-mute">{p.tasks.join(", ")}</span>
                <span className="w-12 flex-none truncate text-xs text-mute">{shortRepo(p.repository)}</span>
                <CIIcon state={p.ci_state} />
                <span className="w-[52px] flex-none text-right text-xs text-mute">{ago(p.updated_at)}</span>
              </div>
            )}
          />
        )}
      </section>
      {focused ? <PRDetail pr={focused} onOpenTask={openTask} /> : <aside className="max-w-[520px] min-w-0 flex-[1_1_460px]" />}
    </>
  );
}

const reviewText: Record<string, string> = {
  approved: "Approved",
  changes_requested: "Changes requested",
  review_required: "Not reviewed",
};

/** Why a PR is in Needs fixes, from what GitHub reports. */
function fixReasons(p: PullRequest): string[] {
  const r: string[] = [];
  if (p.ci_state === "failure") r.push("CI is failing.");
  if (p.review_decision === "changes_requested") r.push("A review requested changes.");
  if (p.mergeable === "conflicting") r.push("It conflicts with the base branch.");
  return r;
}

function PRDetail({ pr, onOpenTask }: { pr: PullRequest; onOpenTask: () => void }) {
  // Only PRs in the listed groups can be focused.
  const style = groupStyle[pr.group]!;
  const taskId = pr.tasks[0];
  const { data: task } = useQuery({ queryKey: keys.task(taskId ?? ""), queryFn: () => api.task(taskId!), enabled: !!taskId });
  const reasons = pr.group === "needs_fixes" ? fixReasons(pr) : [];
  return (
    <aside aria-label={`#${pr.number} details`} className="flex max-w-[520px] min-w-0 flex-[1_1_460px] flex-col bg-bg">
      <div className="flex h-12 flex-none items-center gap-2 border-b border-line px-6 text-[12.5px] text-mute">
        <span className="font-mono">#{pr.number}</span>
        <span>·</span>
        <span>{shortRepo(pr.repository)}</span>
        <span className="flex-1" />
        <span>Updated {ago(pr.updated_at)}</span>
      </div>
      <div className="flex min-h-0 flex-1 flex-col gap-5 overflow-auto px-6 pt-[22px] pb-6">
        <div className="flex flex-col gap-2.5">
          <span className="self-start">
            <Chip color={style.color} border={style.border}>
              {style.label}
            </Chip>
          </span>
          <h2 className="m-0 text-xl leading-[1.35] font-semibold text-ink-strong">{pr.title}</h2>
          <div className="font-mono text-xs text-mute">
            {pr.head_ref}
            {pr.author ? ` · ${pr.author}` : ""}
          </div>
        </div>
        <div className="grid grid-cols-[96px_minmax(0,1fr)] items-center gap-y-2.5 text-[13px]">
          <span className="text-mute">Task</span>
          <span className="min-w-0 truncate">
            {taskId ? (
              <>
                <span className="font-mono text-ink-soft">{pr.tasks.join(", ")}</span> {task?.title}
              </>
            ) : (
              <span className="text-mute">Not linked (link it with fury pr link)</span>
            )}
          </span>
          <span className="text-mute">CI</span>
          <span className="flex items-center gap-1.5">
            <CIIcon state={pr.ci_state} decorative />
            {{ success: "Passed", failure: "Failed", pending: "Running", none: "None" }[pr.ci_state] ?? pr.ci_state}
          </span>
          <span className="text-mute">Review</span>
          <span>{reviewText[pr.review_decision ?? ""] ?? "No review required"}</span>
          <span className="text-mute">Mergeable</span>
          <span>{{ mergeable: "Mergeable", conflicting: "Conflicts", unknown: "Checking" }[pr.mergeable] ?? pr.mergeable}</span>
          <span className="text-mute">Changes</span>
          <span>
            <span className="text-ok">+{pr.additions}</span> <span className="text-bad">−{pr.deletions}</span>
          </span>
        </div>
        {reasons.length > 0 && (
          <div className="rounded-lg border border-[#4D3A14] bg-[#1A150C] px-3.5 py-3 text-[13px] leading-[1.65] text-[#E6D3AE]">{reasons.join(" ")}</div>
        )}
        <div className="h-px bg-line" />
        <div className="text-xs text-mute">Last synced {ago(pr.synced_at)} · See GitHub for the diff and CI details</div>
      </div>
      <div className="flex flex-none flex-wrap items-center gap-2 border-t border-line px-6 py-3">
        <a
          href={pr.url}
          target="_blank"
          rel="noreferrer"
          className="inline-flex h-8 items-center gap-2 rounded-[7px] bg-accent px-3 text-[13px] font-medium text-bg no-underline hover:bg-white"
        >
          Open on GitHub <Kbd inverted>O</Kbd>
        </a>
        <Button onClick={onOpenTask} disabled={!taskId}>
          Open task <Kbd>T</Kbd>
        </Button>
        <span className="flex-1" />
        <span className="flex items-center gap-1.5 text-xs text-mute">
          <Kbd>J</Kbd>
          <Kbd>K</Kbd>Move
        </span>
      </div>
    </aside>
  );
}
