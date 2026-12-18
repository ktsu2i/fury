import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import { api, keys, type Task } from "../lib/api";
import { dateGroup, type DateGroup } from "../lib/format";
import { useKeys } from "../lib/keyboard";
import { GroupedList, type Group } from "../components/GroupedList";
import { Button, Empty, Kbd, PaneHeader } from "../components/ui";
import { TaskDetail } from "../features/tasks/TaskDetail";
import { TaskRow } from "../features/tasks/TaskRow";
import { DismissDialog, LabelMenu, PriorityMenu } from "../features/tasks/Menus";
import { useTaskActions } from "../features/tasks/actions";
import { useSelection } from "../features/tasks/useTriage";
import { QueryBar } from "../features/inbox/QueryBar";

type Search = { repo?: string; q?: string; sel?: string; sort?: string };

export const DEFAULT_INBOX_QUERY = "status:inbox";

export const Route = createFileRoute("/inbox")({
  validateSearch: (s: Record<string, unknown>): Search => ({
    repo: typeof s.repo === "string" && s.repo ? s.repo : undefined,
    q: typeof s.q === "string" && s.q ? s.q : undefined,
    sel: typeof s.sel === "string" && s.sel ? s.sel : undefined,
    sort: typeof s.sort === "string" && s.sort ? s.sort : undefined,
  }),
  component: Inbox,
});

const sorts = [
  { v: undefined, label: "Newest" },
  { v: "priority", label: "Priority" },
  { v: "updated", label: "Updated" },
] as const;

function Inbox() {
  const search = Route.useSearch();
  const navigate = useNavigate({ from: "/inbox" });
  const q = search.q ?? DEFAULT_INBOX_QUERY;
  const setSel = (sel: string | undefined) => void navigate({ search: (s) => ({ ...s, sel }), replace: true });

  const { data: tasks = [], isPending, error } = useQuery({
    queryKey: keys.tasks({ repo: search.repo, q, sort: search.sort }),
    queryFn: () => api.tasks({ repo: search.repo, q, sort: search.sort }),
    placeholderData: (prev) => prev,
  });
  const ids = useMemo(() => tasks.map((t) => t.id), [tasks]);
  const s = useSelection(ids, search.sel, setSel);
  const focusedTask = tasks.find((t) => t.id === s.focused);

  const { data: cfg } = useQuery({
    queryKey: keys.config(focusedTask?.repository ?? search.repo),
    queryFn: () => api.config(focusedTask?.repository ?? search.repo),
  });
  const levels = cfg?.priorities.values ?? ["high", "medium", "low"];

  const groups = useMemo((): Group<Task>[] => {
    if (search.sort) return [{ key: "all", label: search.sort === "priority" ? "By priority" : "By update", items: tasks }];
    const order: DateGroup[] = ["Today", "Yesterday", "This week", "Older"];
    const by = new Map<DateGroup, Task[]>(order.map((g) => [g, []]));
    for (const t of tasks) by.get(dateGroup(t.created_at))!.push(t);
    return order.map((g) => ({ key: g, label: g, items: by.get(g)! }));
  }, [tasks, search.sort]);

  const act = useTaskActions();
  const [dismissFor, setDismissFor] = useState<string[] | null>(null);
  const [menu, setMenu] = useState<"priority" | "labels" | null>(null);

  // Reading a task for a moment marks it seen.
  const seenMutate = act.seen.mutate;
  useEffect(() => {
    if (!focusedTask?.unseen) return;
    const id = focusedTask.id;
    const timer = setTimeout(() => seenMutate([id]), 800);
    return () => clearTimeout(timer);
  }, [focusedTask?.id, focusedTask?.unseen, seenMutate]);

  // Triaged tasks drop out of a status:inbox query, so focus moves on.
  const leaves = q.includes("status:inbox");
  const approve = () => {
    const ids = s.targets();
    if (!ids.length) return;
    if (leaves) setSel(s.nextAfter(ids));
    act.approve.mutate(ids);
    s.clear();
  };
  const dismiss = (ids: string[], note: string) => {
    if (leaves) setSel(s.nextAfter(ids));
    act.dismiss.mutate({ ids, note });
    s.clear();
  };
  const sync = () => void api.sync(search.repo).catch(() => undefined);

  useKeys(
    {
      j: () => s.move(1),
      ArrowDown: () => s.move(1),
      k: () => s.move(-1),
      ArrowUp: () => s.move(-1),
      a: approve,
      x: () => {
        const ids = s.targets();
        if (ids.length) setDismissFor(ids);
      },
      " ": () => s.focused && s.toggle(s.focused),
      Escape: () => s.clear(),
      "mod+z": () => act.undo.mutate(),
      p: () => focusedTask && setMenu("priority"),
      l: () => focusedTask && setMenu("labels"),
      r: sync,
    },
    dismissFor === null && menu === null,
  );

  const sortIdx = Math.max(0, sorts.findIndex((x) => x.v === search.sort));

  return (
    <>
      <section aria-label="Inbox" className="relative flex min-w-0 flex-[999_1_520px] flex-col border-r border-line">
        <PaneHeader>
          <h1 className="m-0 text-sm font-semibold text-ink-strong">Inbox</h1>
          <span className="text-[13px] text-mute">{tasks.length}</span>
          <span className="flex-1" />
          <Button
            onClick={() => {
              const next = sorts[(sortIdx + 1) % sorts.length]!;
              void navigate({ search: (x) => ({ ...x, sort: next.v }) });
            }}
          >
            Sort: {sorts[sortIdx]!.label}
          </Button>
        </PaneHeader>
        <QueryBar
          value={q}
          defaultQuery={DEFAULT_INBOX_QUERY}
          onSubmit={(nq) => void navigate({ search: (x) => ({ ...x, q: nq === DEFAULT_INBOX_QUERY ? undefined : nq, sel: undefined }) })}
        />
        {error ? (
          <Empty>{error.message}</Empty>
        ) : (
          <GroupedList
            label="Tasks"
            groups={groups}
            getId={(t) => t.id}
            focusedId={s.focused}
            empty={<Empty>{isPending ? "Loading…" : "Inbox zero"}</Empty>}
            renderRow={(t) => (
              <TaskRow
                task={t}
                levels={levels}
                focused={t.id === s.focused}
                checked={s.checked.has(t.id)}
                showUnread
                onClick={() => setSel(t.id)}
                onCheck={() => s.toggle(t.id)}
              />
            )}
          />
        )}
        {s.checked.size > 0 && (
          <div className="absolute bottom-5 left-1/2 flex -translate-x-1/2 items-center gap-2 rounded-[10px] border border-edge bg-raised py-1.5 pr-1.5 pl-3.5 text-[13px] whitespace-nowrap shadow-[0_8px_24px_rgba(0,0,0,.45)]">
            <span>{s.checked.size} selected</span>
            <span className="mx-1 h-[18px] w-px bg-edge" />
            <Button kind="primary" onClick={approve}>
              Approve <Kbd inverted>A</Kbd>
            </Button>
            <Button onClick={() => setDismissFor(s.targets())}>
              Dismiss <Kbd>X</Kbd>
            </Button>
            <Button kind="ghost" onClick={s.clear}>
              Clear <Kbd>Esc</Kbd>
            </Button>
          </div>
        )}
      </section>
      {focusedTask ? (
        <TaskDetail
          id={focusedTask.id}
          levels={levels}
          footer={
            <>
              {focusedTask.status === "inbox" || focusedTask.status === "dismissed" ? (
                <Button kind="primary" onClick={approve}>
                  Approve <Kbd inverted>A</Kbd>
                </Button>
              ) : null}
              {focusedTask.status === "inbox" || focusedTask.status === "todo" ? (
                <Button onClick={() => setDismissFor(s.targets())}>
                  Dismiss <Kbd>X</Kbd>
                </Button>
              ) : null}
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
        onConfirm={(note) => dismissFor && dismiss(dismissFor, note)}
      />
    </>
  );
}
