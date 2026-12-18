import { useEffect, useRef, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  type Config,
  type Task,
  type PR,
  type Write,
  request,
  patch,
  statuses,
} from "./api";
import { Detail, Editor, Row, Status } from "./tasks";
import { PullRequests, finished } from "./prs";
import {
  Band,
  Icon,
  Kbd,
  StatusMark,
  statusColor,
  css,
  day,
  icons,
  palette,
  title,
} from "./ui";

const days = ["Today", "Yesterday", "This week", "Earlier"];
const pages = [
  ["Inbox", icons.inbox],
  ["Tasks", icons.tasks],
  ["Pull Requests", icons.pr],
] as const;

function useData<T>(path: string, enabled = true) {
  return useQuery({
    queryKey: [path],
    queryFn: () => request<T>(path),
    enabled,
    retry: false,
  });
}

export function App() {
  const client = useQueryClient();
  const [page, setPage] = useState("Inbox");
  const [repo, setRepo] = useState(
    new URLSearchParams(location.search).get("repo") ?? "",
  );
  const [query, setQuery] = useState("");
  // Done and Dismissed are folded on the Tasks screen until opened.
  const [unfolded, setUnfolded] = useState<string[]>([]);
  const [selected, setSelected] = useState<string[]>([]);
  const [active, setActive] = useState("");
  const [editor, setEditor] = useState<Task | "new">();
  const search = useRef<HTMLInputElement>(null);
  const inbox = page === "Inbox",
    prs = page === "Pull Requests";
  const config = useData<Config>("config");
  const cfg = config.data;
  // Both are fetched on every page, so the repository list and its counts
  // do not depend on which page is open.
  const all = useData<Task[]>("tasks?q=is:open,closed");
  const pulls = useData<PR[]>("prs");
  const q = [inbox ? "status:inbox" : "is:open,closed", query]
    .join(" ")
    .trim();
  const tasks = useData<Task[]>(
    "tasks?" + new URLSearchParams({ q, repo }),
    !prs,
  );
  // Rows are shown in groups: the Inbox by date, Tasks by status. Keys move
  // through them in the order shown.
  const order = inbox ? days : statuses;
  const groups = Object.entries(
    Object.groupBy(tasks.data ?? [], (t) =>
      inbox ? day(t.updated_at) : t.status,
    ),
  ).sort(([a], [b]) => order.indexOf(a) - order.indexOf(b));
  const folds = (name: string) =>
    !inbox && groups.length > 1 && ["done", "dismissed"].includes(name);
  const folded = (name: string) => folds(name) && !unfolded.includes(name);
  const rows = groups.flatMap(([name, g]) => (folded(name) ? [] : g!));
  const current = rows.find((t) => t.id === active) ?? rows[0];
  const batch = rows.filter((t) => selected.includes(t.id));
  const writing = useRef(false);
  const mutation = useMutation({
    mutationFn: ({ path, data }: { path: string; data: object }) =>
      request(path, data),
    onSettled: async () => {
      try {
        await client.invalidateQueries();
      } finally {
        writing.current = false;
      }
    },
  });
  const write: Write = (path, data, done) => {
    if (writing.current) return;
    writing.current = true;
    mutation.mutate(
      { path, data },
      {
        onSuccess: () => {
          setSelected([]);
          done?.();
        },
      },
    );
  };
  useEffect(() => {
    const events = new EventSource("/api/events");
    const refresh = () => {
      void client.invalidateQueries();
    };
    events.addEventListener("hello", refresh);
    events.addEventListener("change", refresh);
    return () => events.close();
  }, [client]);

  function navigate(name: string, filter = "") {
    setPage(name);
    setQuery(filter);
    setActive("");
    setSelected([]);
    mutation.reset();
  }
  function toggle(id: string) {
    setSelected((s) =>
      s.includes(id) ? s.filter((x) => x !== id) : [...s, id],
    );
  }
  function changeStatus(status: string) {
    const targets = batch.length ? batch : current ? [current] : [];
    if (targets.length) write("edit", patch(targets, { status }));
  }
  useEffect(() => {
    function key(e: KeyboardEvent) {
      if (
        prs ||
        editor ||
        e.altKey ||
        e.ctrlKey ||
        e.metaKey ||
        (e.target instanceof HTMLElement &&
          e.target.matches("input,select,textarea"))
      )
        return;
      const i = current ? rows.indexOf(current) : 0;
      switch (e.key) {
        case "/":
          search.current?.focus();
          break;
        case "j":
        case "ArrowDown":
        case "k":
        case "ArrowUp": {
          const next =
            rows[i + (e.key === "j" || e.key === "ArrowDown" ? 1 : -1)];
          if (next) {
            setActive(next.id);
            document
              .getElementById(next.id)
              ?.scrollIntoView({ block: "nearest" });
          }
          break;
        }
        case " ":
          if (current && inbox) toggle(current.id);
          break;
        case "Escape":
          setSelected([]);
          break;
        case "u":
          write("undo", {});
          break;
        case "a":
          changeStatus("todo");
          break;
        case "x":
          changeStatus("dismissed");
          break;
        default: {
          const status = statuses[Number(e.key) - 1];
          if (!status) return;
          changeStatus(status);
        }
      }
      e.preventDefault();
    }
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  });
  const scoped = (pulls.data ?? []).filter((p) => !repo || p.repo === repo);
  // What each page counts: the Inbox its tasks, Tasks the open ones, Pull
  // Requests the open PRs. No merged or closed PRs, no done or dismissed
  // tasks.
  const open = (name: string): { repo: string }[] =>
    name === "Pull Requests"
      ? (pulls.data ?? []).filter((p) => !finished.includes(p.group))
      : (all.data ?? []).filter((t) =>
          name === "Inbox"
            ? t.status === "inbox"
            : !["done", "dismissed"].includes(t.status),
        );
  const live = open(page);
  // The same on every page, and a fixed order, so neither switching pages
  // nor picking a repository moves one (or its color): fury.yaml's repos as
  // listed, then those of any task or PR alphabetically, then the one picked
  // from the URL if nothing names it.
  const repos = [
    ...new Set([
      ...(cfg?.repos ?? []),
      ...[...(all.data ?? []), ...(pulls.data ?? [])].map((t) => t.repo).sort(),
      repo,
    ]),
  ].filter(Boolean);
  const error =
    config.error ?? (prs ? pulls.error : tasks.error) ?? mutation.error;
  const busy = mutation.isPending;
  const count = (name: string) =>
    (name === "Pull Requests" ? pulls : all).data &&
    open(name).filter((t) => !repo || t.repo === repo).length;
  const nav =
    "flex h-[30px] w-full cursor-pointer items-center gap-2.5 rounded-md border-0 bg-transparent px-2.5 text-left text-[13px] text-ink-soft hover:bg-raised aria-[current=true]:bg-active aria-[current=true]:text-ink-strong max-lg:w-auto max-lg:whitespace-nowrap";
  const heading = "m-0 px-2.5 pt-[18px] pb-1.5 text-[11.5px] font-medium text-mute max-lg:hidden";
  return (
    <div className="flex h-full flex-col overflow-auto lg:grid lg:grid-cols-[232px_minmax(0,1fr)_minmax(360px,520px)] lg:grid-rows-[minmax(0,1fr)] lg:overflow-hidden">
      <nav
        aria-label="fury"
        className="flex min-h-0 flex-col gap-0.5 overflow-auto border-line bg-side px-2.5 py-3.5 max-lg:flex-row max-lg:flex-wrap max-lg:items-center max-lg:border-b lg:border-r"
      >
        <div className="flex items-center gap-2.5 px-2.5 pt-0.5 pb-3.5 text-sm font-semibold text-ink-strong max-lg:pb-0.5">
          <img width="24" height="24" src="/favicon.svg" alt="" />
          fury
        </div>
        <div className="mb-3.5 flex gap-1.5 max-lg:mb-0">
          <button
            type="button"
            className={css.btn + " flex-1 border border-line bg-panel font-normal text-mute hover:bg-raised"}
            onClick={() => search.current?.focus()}
            disabled={prs}
          >
            <Icon d={icons.search} />
            <span className="flex-1 text-left">Search</span>
            <Kbd>/</Kbd>
          </button>
          <button
            type="button"
            aria-label="New task"
            title="New task"
            className={css.btn + " border border-line bg-panel px-2 text-ink-soft hover:bg-raised"}
            onClick={() => {
              mutation.reset();
              setEditor("new");
            }}
          >
            <Icon d={icons.plus} />
          </button>
        </div>
        {pages.map(([name, d]) => (
          <button
            key={name}
            type="button"
            className={nav}
            aria-current={page === name}
            onClick={() => navigate(name)}
          >
            <Icon d={d} />
            <span className="flex-1">{name}</span>
            <span className="text-xs text-mute">{count(name)}</span>
          </button>
        ))}
        {cfg?.views?.length ? <h2 className={heading}>Views</h2> : null}
        {cfg?.views?.map((v) => (
          <button
            key={v.name}
            type="button"
            className={nav}
            onClick={() => navigate("Tasks", v.query)}
          >
            <Icon d={icons.view} />
            <span className="flex-1">{v.name}</span>
          </button>
        ))}
        <h2 className={heading}>Repositories</h2>
        {["", ...repos].map((r, i) => (
          <button
            key={r}
            type="button"
            className={nav}
            aria-current={repo === r}
            onClick={() => {
              setRepo(r);
              setSelected([]);
              setActive("");
            }}
          >
            <span
              aria-hidden="true"
              className="mx-1 size-2 flex-none rounded-xs"
              style={{ background: r ? palette[(i - 1) % palette.length] : "#8a8f98" }}
            />
            <span className="flex-1 truncate">{r || "All repositories"}</span>
            <span className="text-xs text-mute">
              {(r ? live.filter((t) => t.repo === r).length : live.length) ||
                null}
            </span>
          </button>
        ))}
        <div className="mt-auto flex flex-col gap-1 border-t border-line px-2.5 pt-3 pb-0.5 text-xs leading-relaxed text-mute max-lg:hidden">
          {!prs && (
            <dl className="m-0 mb-1 grid grid-cols-[auto_1fr] items-center gap-x-2.5 gap-y-1">
              {[
                ["A", "Accept"],
                ["X", "Dismiss"],
                ["Space", "Select"],
                ["1–6", "Set status"],
                ["U", "Undo"],
              ].map(([k, label]) => (
                <div key={k} className="contents">
                  <dt>
                    <Kbd>{k}</Kbd>
                  </dt>
                  <dd className="m-0">{label}</dd>
                </div>
              ))}
            </dl>
          )}
          <span className="font-mono">{location.host}</span>
        </div>
      </nav>
      {error && !editor && (
        <div
          className="fixed top-4 left-1/2 z-20 -translate-x-1/2 rounded-lg border border-[#4d1f21] bg-[#1a0f10] px-4 py-2.5 text-[13px] text-[#f0c4c6]"
          role="alert"
        >
          {error.message}
        </div>
      )}
      {prs ? (
        <PullRequests
          items={scoped}
          sync={() => write("sync", { repo })}
          busy={busy}
        />
      ) : (
        <>
          <main className={css.list}>
            <header className={css.bar}>
              <h1 className={css.h1}>{page}</h1>
              <span className="text-[13px] text-mute">{rows.length}</span>
              <span className="flex-1" />
              {inbox && (
                <button
                  type="button"
                  className={css.btn + " " + css.quiet}
                  onClick={() =>
                    setSelected(batch.length ? [] : rows.map((t) => t.id))
                  }
                >
                  {batch.length ? "Clear selection" : "Select all"}
                </button>
              )}
              <button
                type="button"
                className={css.btn + " " + css.quiet}
                disabled={busy}
                onClick={() => write("undo", {})}
              >
                Undo <Kbd>U</Kbd>
              </button>
            </header>
            <div className="flex min-h-11 flex-none flex-wrap items-center gap-2.5 border-b border-line px-5 py-2">
              <label htmlFor="query" className="text-xs whitespace-nowrap text-mute">
                Query
              </label>
              <input
                id="query"
                ref={search}
                type="search"
                aria-label="Search"
                placeholder={
                  inbox ? "Filter the Inbox, e.g. type:bug" : "Search tasks or filter, e.g. status:todo"
                }
                value={query}
                onChange={(e) => {
                  setQuery(e.target.value);
                  setSelected([]);
                }}
                className={css.field + " flex-1 font-mono"}
              />
            </div>
            <div className="flex-1 overflow-auto pb-20">
              {!groups.length && !tasks.error && (
                <p className={css.empty}>
                  {tasks.isPending
                    ? "Loading…"
                    : inbox && !query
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
                      folds(name)
                        ? () =>
                            setUnfolded((u) =>
                              u.includes(name)
                                ? u.filter((x) => x !== name)
                                : [...u, name],
                            )
                        : undefined
                    }
                  >
                    {!inbox && <StatusMark status={name} />}
                    {inbox ? name : title(name)}
                  </Band>
                  {!folded(name) && group!.map((t) => (
                    <Row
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
              <div
                role="toolbar"
                aria-label="Selection"
                className="absolute bottom-5 left-1/2 flex w-max max-w-[calc(100%-24px)] -translate-x-1/2 flex-wrap items-center gap-2 rounded-[10px] border border-edge bg-raised py-1.5 pr-1.5 pl-3.5 text-[13px] whitespace-nowrap shadow-[0_8px_24px_rgba(0,0,0,.45)]"
              >
                <span>{batch.length} selected</span>
                <span aria-hidden="true" className="mx-1 h-[18px] w-px bg-edge" />
                <button
                  type="button"
                  disabled={busy}
                  className={css.btn + " " + css.primary}
                  onClick={() => changeStatus("todo")}
                >
                  Accept <Kbd dark>A</Kbd>
                </button>
                <button
                  type="button"
                  disabled={busy}
                  className={css.btn + " " + css.ghost}
                  onClick={() => changeStatus("dismissed")}
                >
                  Dismiss <Kbd>X</Kbd>
                </button>
                <Status onChange={changeStatus} />
                <button
                  type="button"
                  className={css.btn + " border-0 bg-transparent text-mute hover:text-ink"}
                  onClick={() => setSelected([])}
                >
                  Clear <Kbd>Esc</Kbd>
                </button>
              </div>
            )}
          </main>
          {current && cfg && (
            <Detail
              key={current.id}
              task={current}
              cfg={cfg}
              busy={busy}
              write={write}
              edit={() => {
                mutation.reset();
                setEditor(current);
              }}
            />
          )}
        </>
      )}
      {editor && cfg && (
        <Editor
          task={editor === "new" ? undefined : editor}
          cfg={{ ...cfg, repos }}
          repo={repo}
          busy={busy}
          write={write}
          error={mutation.error?.message}
          close={() => setEditor(undefined)}
        />
      )}
    </div>
  );
}
