import { type ReactNode, useState } from "react";
import type { Write } from "../../lib/api";
import { day, title } from "../../lib/format";
import { Alert } from "../../ui/Alert";
import { Band } from "../../ui/Band";
import { css } from "../../ui/css";
import { Kbd } from "../../ui/Kbd";
import type { Config } from "../config/config";
import { fromView, taskQuery } from "./query";
import { DetailsToggle } from "./DetailsToggle";
import { SelectionBar } from "./SelectionBar";
import { StatusMark, statusColor } from "./status";
import { TaskDetail } from "./TaskDetail";
import { TaskFilters } from "./TaskFilters";
import { TaskRow } from "./TaskRow";
import { saveSort, savedSort, sortTasks } from "./sort";
import { TaskSort } from "./TaskSort";
import { patch, statuses, type Task, useTasks } from "./tasks";
import { useTaskKeys } from "./useTaskKeys";

const days = ["Today", "Yesterday", "This week", "Earlier"];

/**
 * The Inbox, the Tasks page or a saved view of it: a list of tasks in groups
 * and the current one beside it. Mount it anew for each visit, so a visit
 * starts unfiltered (or with the view's terms) and with nothing selected.
 */
export function TasksPage({
  inbox,
  heading,
  view,
  cfg,
  repo,
  search,
  repoFilter,
  write,
  busy,
  editing,
  error,
  details,
  onDetails,
  onEdit,
}: {
  inbox: boolean;
  heading: string;
  /** The saved view's query, if the page shows one. */
  view: string;
  cfg?: Config;
  repo: string;
  /** Plain words from the sidebar's search box. */
  search: string;
  repoFilter: ReactNode;
  write: Write;
  busy: boolean;
  /** The editor dialog is open: keys and alerts are left to it. */
  editing: boolean;
  /** An error of the page around this one, shown before the list's own. */
  error?: Error | null;
  /** The current task is shown beside the list. */
  details: boolean;
  onDetails: () => void;
  onEdit: (task: Task) => void;
}) {
  // The dropdowns above the list, by query key, starting with the terms of
  // the view they can show.
  const [filters, setFilters] = useState<Record<string, string>>(() =>
    view && cfg ? fromView(view, cfg).filters : {},
  );
  // Status groups folded (true) or opened (false) by a click on their band.
  // Unclicked, Done and Dismissed start folded.
  const [folds, setFolds] = useState<Record<string, boolean>>({});
  // The order of rows within each group, kept for the next visit.
  const [sort, setSort] = useState(savedSort);
  const [selected, setSelected] = useState<string[]>([]);
  const [active, setActive] = useState("");
  // A new repository or search starts the list over: nothing selected.
  const scope = repo + "\n" + search;
  const [seen, setSeen] = useState(scope);
  if (seen !== scope) {
    setSeen(scope);
    setSelected([]);
    setActive("");
  }

  const filtered = Object.values(filters).some(Boolean);
  const q = taskQuery({
    inbox,
    view: cfg ? fromView(view, cfg).rest : "",
    filters,
    search,
  });
  const tasks = useTasks(q, repo);
  // Rows are shown in groups: the Inbox by date, Tasks by status, each in the
  // chosen order. Keys move through them in the order shown.
  const order = inbox ? days : statuses;
  const sorted = sortTasks(tasks.data ?? [], sort, cfg?.priorities.values ?? []);
  const groups = Object.entries(
    Object.groupBy(sorted, (t) => (inbox ? day(t.updated_at) : t.status)),
  ).toSorted(([a], [b]) => order.indexOf(a) - order.indexOf(b));
  // A lone group has nothing to fold under, so it is always open.
  const folding = !inbox && groups.length > 1;
  const folded = (name: string) => folding && (folds[name] ?? ["done", "dismissed"].includes(name));
  const rows = groups.flatMap(([name, g]) => (folded(name) ? [] : g!));
  const current = rows.find((t) => t.id === active) ?? rows[0];
  // The detail pane shows when it is wanted and has a task to show.
  const pane = details && current && cfg;
  const batch = rows.filter((t) => selected.includes(t.id));

  // A write made here clears the selection once it has succeeded.
  const run: Write = (path, data, done) =>
    write(path, data, () => {
      setSelected([]);
      done?.();
    });
  function toggle(id: string) {
    setSelected((s) => (s.includes(id) ? s.filter((x) => x !== id) : [...s, id]));
  }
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
    clear: () => setSelected([]),
    undo: () => run("undo", {}),
    status: changeStatus,
    details: onDetails,
  });

  return (
    <>
      <Alert error={error ?? tasks.error} hidden={editing} />
      <main className={css.list}>
        <header className={css.bar}>
          <h1 className={css.h1}>{heading}</h1>
          <span className="text-[13px] text-mute">{rows.length}</span>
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
          <button
            type="button"
            className={css.btn + " " + css.quiet}
            disabled={busy}
            onClick={() => run("undo", {})}
          >
            Undo <Kbd>U</Kbd>
          </button>
          {!pane && <DetailsToggle open={details} onToggle={onDetails} />}
        </header>
        <TaskFilters
          inbox={inbox}
          cfg={cfg}
          repoFilter={repoFilter}
          filters={filters}
          onChange={(f) => {
            setFilters(f);
            setSelected([]);
            setActive("");
          }}
          sort={
            <TaskSort
              sort={sort}
              onChange={(s) => {
                saveSort(s);
                setSort(s);
              }}
            />
          }
        />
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
                    onOpen={() => setActive(t.id)}
                    checkbox={
                      inbox && (
                        <input
                          type="checkbox"
                          aria-label={"Select " + t.id}
                          checked={selected.includes(t.id)}
                          onChange={() => toggle(t.id)}
                          className="size-[14px] flex-none cursor-pointer accent-accent"
                        />
                      )
                    }
                  />
                ))}
            </section>
          ))}
        </div>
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
          onHide={onDetails}
        />
      )}
    </>
  );
}
