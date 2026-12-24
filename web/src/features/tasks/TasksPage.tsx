import { type ReactNode, useCallback, useState } from "react";
import type { Write } from "../../lib/api";
import { ago, day, repoWidth, title } from "../../lib/format";
import { useSort } from "../../lib/sort";
import { Alert } from "../../ui/Alert";
import { Band } from "../../ui/Band";
import { css } from "../../ui/css";
import { SortPicker } from "../../ui/SortPicker";
import type { Config } from "../config/config";
import { taskQuery } from "./query";
import { SelectionBar } from "./SelectionBar";
import { StatusMark, statusColor } from "./status";
import { TaskDetail } from "./TaskDetail";
import { TaskFilters } from "./TaskFilters";
import { TaskRow } from "./TaskRow";
import { sortTasks, taskSorting } from "./sort";
import { patch, statuses, type Task, useTasks } from "./tasks";
import { type Change, UndoToast } from "./UndoToast";
import { useTaskKeys } from "./useTaskKeys";

const days = ["Today", "Yesterday", "This week", "Earlier"];

/** Mount it anew for each visit, so a visit starts with nothing selected. */
export function TasksPage({
  inbox,
  heading,
  rest,
  filters,
  onFilters,
  cfg,
  repo,
  search,
  repoFilter,
  write,
  busy,
  saving,
  editing,
  error,
  onEdit,
}: {
  inbox: boolean;
  heading: string;
  rest: string;
  filters: Record<string, string>;
  onFilters: (filters: Record<string, string>) => void;
  cfg?: Config;
  repo: string;
  search: string;
  repoFilter: ReactNode;
  write: Write;
  busy: boolean;
  saving: boolean;
  editing: boolean;
  error?: Error | null;
  onEdit: (task: Task) => void;
}) {
  const [folds, setFolds] = useState<Record<string, boolean>>({});
  const [sort, setSort] = useSort(taskSorting);
  const [selected, setSelected] = useState<string[]>([]);
  const [active, setActive] = useState("");
  const [fallback, setFallback] = useState<string>();
  const [open, setOpen] = useState(false);
  const [change, setChange] = useState<Change>({ seq: 0, status: "", before: {} });
  const scope = repo + "\n" + search;
  const [seen, setSeen] = useState(scope);
  if (seen !== scope) {
    setSeen(scope);
    setSelected([]);
    setActive("");
    setOpen(false);
  }

  const filtered = Object.values(filters).some(Boolean);
  const q = taskQuery({
    inbox,
    view: rest,
    filters,
    search,
  });
  const tasks = useTasks(q, repo);
  const order = inbox ? days : statuses;
  const warnings = tasks.data?.warnings ?? [];
  const sorted = sortTasks(tasks.data?.tasks ?? [], sort, cfg?.priorities.values ?? []);
  const groups = Object.entries(
    Object.groupBy(sorted, (t) => (inbox ? day(t.updated_at) : t.status)),
  ).toSorted(([a], [b]) => order.indexOf(a) - order.indexOf(b));
  // A lone group has nothing to fold under, so it is always open.
  const folding = !inbox && groups.length > 1;
  const folded = (name: string) => folding && (folds[name] ?? ["done", "dismissed"].includes(name));
  const rows = groups.flatMap(([name, g]) => (folded(name) ? [] : g!));
  const width = repoWidth(groups.flatMap(([, g]) => g!.map((t) => t.repo)));
  const current =
    rows.find((t) => t.id === active) ?? rows.find((t) => t.id === fallback) ?? rows[0];
  const pane = open && current && cfg;
  const chosen = new Set(selected);
  const batch = rows.filter((t) => chosen.has(t.id));

  const run: Write = (path, data, done) => {
    const { ids = [], status } = data as { ids?: string[]; status?: string };
    const changing = new Set(ids);
    if (current && changing.has(current.id)) {
      const at = rows.indexOf(current);
      const stays = (t: Task) => !changing.has(t.id);
      // Keep the task itself active, so that undoing the change or failing to
      // save it selects the task again.
      setActive(current.id);
      setFallback((rows.slice(at + 1).find(stays) ?? rows.slice(0, at).findLast(stays))?.id);
    }
    const before = Object.fromEntries(
      sorted
        .filter((t) => status && changing.has(t.id) && t.status !== status)
        .map((t) => [t.id, t.status]),
    );
    write(path, data, () => {
      // Others may have been selected while this was being saved.
      setSelected((s) => s.filter((id) => !changing.has(id)));
      if (status && Object.keys(before).length)
        setChange((c) => ({ seq: c.seq + 1, status, before }));
      done?.();
    });
  };
  function undo() {
    if (saving) return;
    const byStatus = Object.entries(Object.groupBy(Object.entries(change.before), ([, s]) => s));
    setChange({ ...change, before: {} });
    const next = (i: number) => {
      const [status, entries] = byStatus[i] ?? [];
      if (status) write("edit", { ids: entries!.map(([id]) => id), status }, () => next(i + 1));
    };
    next(0);
  }
  const toggle = useCallback((id: string) => {
    setSelected((s) => (s.includes(id) ? s.filter((x) => x !== id) : [...s, id]));
  }, []);
  const openTask = useCallback((id: string) => {
    setActive(id);
    setOpen(true);
  }, []);
  function changeStatus(status: string) {
    const targets = batch.length ? batch : current ? [current] : [];
    if (targets.length) run("edit", patch(targets, { status }));
  }
  useTaskKeys(!editing, {
    move(step) {
      const next = rows[(current ? rows.indexOf(current) : 0) + step];
      if (next) {
        setActive(next.id);
        document.getElementById(next.id)?.scrollIntoView({ block: "nearest" });
      }
    },
    select() {
      if (current && inbox) toggle(current.id);
    },
    clear() {
      if (selected.length) setSelected([]);
      else setOpen(false);
    },
    status: changeStatus,
    details: () => setOpen(!open),
    edit() {
      if (pane) onEdit(current);
    },
  });

  return (
    <>
      <Alert error={error ?? tasks.error} hidden={editing} />
      <main className={css.list}>
        <header className={css.bar}>
          <h1 className={css.h1}>{heading}</h1>
          <span className="text-[14px] text-mute">{rows.length}</span>
          <span className="flex-1" />
          {inbox && (
            <button
              type="button"
              className={css.btn + " " + css.quiet}
              onClick={() => setSelected(batch.length ? [] : rows.map((t) => t.id))}
            >
              {batch.length ? "Clear selection" : "Select all"}
            </button>
          )}
        </header>
        <TaskFilters
          inbox={inbox}
          cfg={cfg}
          repoFilter={repoFilter}
          filters={filters}
          onChange={(f) => {
            onFilters(f);
            setSelected([]);
            setActive("");
            setOpen(false);
          }}
          sort={<SortPicker sorting={taskSorting} sort={sort} onChange={setSort} />}
        />
        {warnings.length > 0 && (
          <div
            role="status"
            className="flex-none border-b border-line px-5 py-2 text-[13px] text-gh-attention"
          >
            Skipped {warnings.length === 1 ? "a file" : warnings.length + " files"} fury cannot
            read:
            <ul className="m-0 mt-1 pl-5 font-mono text-[12.5px]">
              {warnings.map((w) => (
                <li key={w}>{w}</li>
              ))}
            </ul>
          </div>
        )}
        <div className="flex-1 overflow-auto pb-20">
          {!groups.length && !tasks.error && (
            <p className={css.empty}>
              {tasks.isPending
                ? "Loading…"
                : inbox && !search && !filtered
                  ? "Inbox is clear"
                  : "No matching tasks"}
            </p>
          )}
          {groups.map(([name, group]) => (
            <section key={name}>
              <Band
                count={group!.length}
                open={!folded(name)}
                tone={inbox ? undefined : statusColor[name]}
                onToggle={
                  folding ? () => setFolds((f) => ({ ...f, [name]: !folded(name) })) : undefined
                }
              >
                {!inbox && <StatusMark status={name} />}
                {inbox ? name : title(name)}
              </Band>
              {!folded(name) &&
                group!.map((t) => (
                  <TaskRow
                    key={t.id}
                    task={t}
                    current={current === t}
                    repoWidth={width}
                    age={ago(t.updated_at)}
                    selected={inbox ? chosen.has(t.id) : undefined}
                    onToggle={toggle}
                    onOpen={openTask}
                  />
                ))}
            </section>
          ))}
        </div>
        {!editing && !(inbox && batch.length) && Object.keys(change.before).length > 0 && (
          <UndoToast
            key={change.seq}
            change={change}
            busy={saving}
            onUndo={undo}
            onExpire={() => setChange({ ...change, before: {} })}
          />
        )}
        {inbox && batch.length > 0 && (
          <SelectionBar
            count={batch.length}
            busy={busy}
            onStatus={changeStatus}
            onClear={() => setSelected([])}
          />
        )}
      </main>
      {pane && (
        <TaskDetail
          key={current.id}
          task={current}
          cfg={cfg}
          busy={busy}
          write={run}
          edit={() => onEdit(current)}
        />
      )}
    </>
  );
}
