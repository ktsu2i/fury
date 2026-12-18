import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import { api, keys, type Task } from "../lib/api";
import { clock } from "../lib/format";
import { useKeys } from "../lib/keyboard";
import { GroupedList, type Group } from "../components/GroupedList";
import { Button, Chip, Empty, Kbd, PaneHeader } from "../components/ui";
import { groupStyle, StatusIcon, TaskDetail } from "../features/tasks/TaskDetail";
import { TaskRow } from "../features/tasks/TaskRow";
import { DismissDialog, LabelMenu, PriorityMenu } from "../features/tasks/Menus";
import { useTaskActions } from "../features/tasks/actions";
import { useSelection } from "../features/tasks/useTriage";

type Search = { repo?: string; sel?: string; closed?: string };

export const Route = createFileRoute("/tasks")({
  validateSearch: (s: Record<string, unknown>): Search => ({
    repo: typeof s.repo === "string" && s.repo ? s.repo : undefined,
    sel: typeof s.sel === "string" && s.sel ? s.sel : undefined,
    closed: s.closed === "done" || s.closed === "dismissed" || s.closed === "both" ? (s.closed as string) : undefined,
  }),
  component: Tasks,
});

const statuses = [
  { key: "todo", label: "Todo" },
  { key: "in-progress", label: "In Progress" },
  { key: "in-review", label: "In Review" },
  { key: "done", label: "Done" },
  { key: "dismissed", label: "Dismissed" },
] as const;

/** How many finished tasks to show when a closed group is opened. */
const CLOSED_LIMIT = 50;

/** The chip on a row: Stalled, the running Agent, or the PR's group. */
function rowNote(t: Task) {
  if (t.stalled)
    return (
      <Chip color="#E5484D" border="#4D1F21">
        Stalled
      </Chip>
    );
  if (t.status === "in-progress" && t.run?.state === "running") return <Chip>{t.run.agent} · running</Chip>;
  if (t.status === "in-review") {
    const g = t.pull_requests?.find((p) => p.state === "open")?.group;
    if (g && groupStyle[g]) return <Chip color={groupStyle[g]!.color} border={groupStyle[g]!.border}>{groupStyle[g]!.label}</Chip>;
  }
  return null;
}

function Tasks() {
  const search = Route.useSearch();
  const navigate = useNavigate({ from: "/tasks" });
  const setSel = (sel: string | undefined) => void navigate({ search: (s) => ({ ...s, sel }), replace: true });
  const repo = search.repo;

  const open = useQuery({
    queryKey: keys.tasks({ repo, q: "status:todo,in-progress,in-review sort:priority" }),
    queryFn: () => api.tasks({ repo, q: "status:todo,in-progress,in-review sort:priority" }),
  });
  const counts = useQuery({ queryKey: keys.tasks({ repo, q: "is:closed" }), queryFn: () => api.tasks({ repo, q: "is:closed" }) });
  const showDone = search.closed === "done" || search.closed === "both";
  const showDismissed = search.closed === "dismissed" || search.closed === "both";
  const closed = useMemo(() => {
    const all = [...(counts.data ?? [])].sort((a, b) => b.updated_at.localeCompare(a.updated_at));
    return {
      done: all.filter((t) => t.status === "done"),
      dismissed: all.filter((t) => t.status === "dismissed"),
    };
  }, [counts.data]);

  const toggleClosed = (which: "done" | "dismissed") => {
    const d = which === "done" ? !showDone : showDone;
    const x = which === "dismissed" ? !showDismissed : showDismissed;
    void navigate({ search: (s) => ({ ...s, closed: d && x ? "both" : d ? "done" : x ? "dismissed" : undefined }) });
  };

  const groups = useMemo((): Group<Task>[] => {
    const openTasks = open.data ?? [];
    return statuses.map(({ key, label }) => {
      const dot = <StatusIcon status={key} />;
      if (key === "done" || key === "dismissed") {
        const all = closed[key];
        const shown = key === "done" ? showDone : showDismissed;
        return {
          key,
          label: `${label}${shown ? "" : " ▸"}`,
          dot,
          items: shown ? all.slice(0, CLOSED_LIMIT) : [],
          total: all.length,
          onHeaderClick: () => toggleClosed(key),
        };
      }
      // Stalled tasks first within In Progress: they need a person.
      let items = openTasks.filter((t) => t.status === key);
      if (key === "in-progress") items = [...items.filter((t) => t.stalled), ...items.filter((t) => !t.stalled)];
      return { key, label, dot, items };
    });
  }, [open.data, closed, showDone, showDismissed]);

  const ordered = useMemo(() => groups.flatMap((g) => g.items), [groups]);
  const ids = useMemo(() => ordered.map((t) => t.id), [ordered]);
  const s = useSelection(ids, search.sel, setSel);
  const focusedTask = ordered.find((t) => t.id === s.focused);

  const { data: cfg } = useQuery({
    queryKey: keys.config(focusedTask?.repository ?? repo),
    queryFn: () => api.config(focusedTask?.repository ?? repo),
  });
  const levels = cfg?.priorities.values ?? ["high", "medium", "low"];

  const act = useTaskActions();
  const [dismissFor, setDismissFor] = useState<string[] | null>(null);
  const [menu, setMenu] = useState<"priority" | "labels" | null>(null);

  const canRequeue = (t?: Task) => !!t && (t.stalled || t.status === "dismissed" || (t.status === "in-review" && !t.pull_requests?.some((p) => p.state === "open")));
  const canDismiss = (t?: Task) => !!t && (t.status === "todo" || t.status === "inbox");
  const requeue = () => focusedTask && canRequeue(focusedTask) && act.requeue.mutate([focusedTask.id]);

  useKeys(
    {
      j: () => s.move(1),
      ArrowDown: () => s.move(1),
      k: () => s.move(-1),
      ArrowUp: () => s.move(-1),
      r: requeue,
      x: () => canDismiss(focusedTask) && setDismissFor([focusedTask!.id]),
      p: () => focusedTask && setMenu("priority"),
      l: () => focusedTask && setMenu("labels"),
      "mod+z": () => act.undo.mutate(),
    },
    dismissFor === null && menu === null,
  );

  const isPending = open.isPending;
  return (
    <>
      <section aria-label="Tasks" className="flex min-w-0 flex-[999_1_520px] flex-col border-r border-line">
        <PaneHeader>
          <h1 className="m-0 text-sm font-semibold text-ink-strong">Tasks</h1>
          <span className="flex-1" />
          <Button onClick={() => toggleClosed("done")}>{showDone ? "Hide Done" : "Show Done"}</Button>
          <Button onClick={() => toggleClosed("dismissed")}>{showDismissed ? "Hide Dismissed" : "Show Dismissed"}</Button>
        </PaneHeader>
        {open.error ? (
          <Empty>{open.error.message}</Empty>
        ) : (
          <GroupedList
            label="Tasks"
            groups={groups}
            getId={(t) => t.id}
            focusedId={s.focused}
            empty={<Empty>{isPending ? "Loading…" : "No tasks"}</Empty>}
            renderRow={(t) => (
              <TaskRow task={t} levels={levels} focused={t.id === s.focused} onClick={() => setSel(t.id)} extra={rowNote(t)} />
            )}
          />
        )}
      </section>
      {focusedTask ? (
        <TaskDetail
          id={focusedTask.id}
          levels={levels}
          banner={(t) =>
            t.stalled ? (
              <div className="rounded-lg border border-[#4D1F21] bg-[#1A0F10] px-3.5 py-3 text-[13px] leading-[1.65] text-[#F0C4C6]">
                {t.run?.state === "running"
                  ? `The Run's lease (until ${clock(t.run.lease_expires_at)}) has expired and no pull request was opened. The session may have stopped partway.`
                  : "The Run finished but no pull request was found. If the PR body lacks a Task-ID line, link it with fury pr link."}
              </div>
            ) : null
          }
          footer={
            <>
              {canRequeue(focusedTask) && (
                <Button kind="primary" onClick={requeue}>
                  Back to Todo <Kbd inverted>R</Kbd>
                </Button>
              )}
              {canDismiss(focusedTask) && (
                <Button onClick={() => setDismissFor([focusedTask.id])}>
                  Dismiss <Kbd>X</Kbd>
                </Button>
              )}
              <PriorityMenu
                open={menu === "priority"}
                onOpenChange={(o) => setMenu(o ? "priority" : null)}
                levels={levels}
                current={focusedTask.priority}
                onPick={(priority) => act.update.mutate({ id: focusedTask.id, priority })}
              >
                <Button onClick={() => setMenu("priority")}>
                  Priority <Kbd>P</Kbd>
                </Button>
              </PriorityMenu>
              <LabelMenu
                open={menu === "labels"}
                onOpenChange={(o) => setMenu(o ? "labels" : null)}
                groups={cfg?.labels ?? []}
                current={focusedTask.labels}
                onToggle={(label, on) =>
                  act.update.mutate(on ? { id: focusedTask.id, add_labels: [label] } : { id: focusedTask.id, remove_labels: [label] })
                }
              >
                <Button onClick={() => setMenu("labels")}>
                  Labels <Kbd>L</Kbd>
                </Button>
              </LabelMenu>
              <span className="flex-1" />
              <span className="flex items-center gap-1.5 text-xs text-mute">
                <Kbd>J</Kbd>
                <Kbd>K</Kbd>Move
              </span>
            </>
          }
        />
      ) : (
        <aside className="max-w-[520px] min-w-0 flex-[1_1_460px]" />
      )}
      <DismissDialog
        open={dismissFor !== null}
        count={dismissFor?.length ?? 0}
        onOpenChange={(o) => !o && setDismissFor(null)}
        onConfirm={(note) => dismissFor && act.dismiss.mutate({ ids: dismissFor, note })}
      />
    </>
  );
}
