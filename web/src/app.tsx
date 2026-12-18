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
import { PullRequests } from "./prs";
import {
  Band,
  Icon,
  Kbd,
  StatusMark,
  statusColor,
  css,
  day,
  icons,
  title,
  Filter,
  RepoFilter,
} from "./ui";

const days = ["Today", "Yesterday", "This week", "Earlier"];
const pages = [
  ["Inbox", icons.inbox],
  ["Tasks", icons.tasks],
  ["Pull Requests", icons.pr],
] as const;

/**
 * The sidebar's search as query terms: every word must appear in a task's
 * title, body or notes. Each is quoted, so "status:todo" or "-x" is looked
 * for as written rather than read as a filter.
 */
export function words(search: string) {
  return search
    .split(/\s+/)
    .map((w) => w.replaceAll('"', ""))
    .filter(Boolean)
    .map((w) => `"${w}"`);
}

/**
 * Splits a saved view's query in two: the terms the dropdowns above the task
 * list can show (one status, priority or label value they offer) and the
 * rest, which the view keeps applying as written.
 */
export function fromView(query: string, cfg: Config) {
  const options: Record<string, string[]> = {
    status: statuses.filter((s) => s !== "inbox"),
    priority: cfg.priorities.values,
    ...Object.fromEntries(
      (cfg.labels ?? []).map((g) => [g.name, g.values.map((v) => v.name)]),
    ),
  };
  const filters: Record<string, string> = {};
  const rest: string[] = [];
  for (const term of query.match(/(?:[^\s"]+|"[^"]*")+/g) ?? []) {
    const m = /^([^\s:"-][^\s:"]*):([^\s,"]+)$/.exec(term);
    const [, k = "", value = ""] = m ?? [];
    const key = k.toLowerCase();
    if (options[key]?.includes(value) && !(key in filters)) {
      filters[key] = value;
    } else {
      rest.push(term);
    }
  }
  return { filters, rest: rest.join(" ") };
}

function useData<T>(path: string, enabled = true, every?: number) {
  return useQuery({
    queryKey: [path],
    queryFn: () => request<T>(path),
    enabled,
    retry: false,
    refetchInterval: every,
  });
}

/** How often an open PR page asks for PRs again (the server asks GitHub). */
const prInterval = 3 * 60_000;

export function App() {
  const client = useQueryClient();
  const [page, setPage] = useState("Inbox");
  const [repo, setRepo] = useState(
    new URLSearchParams(location.search).get("repo") ?? "",
  );
  // The repository the page was opened on. The server fetches its PRs along
  // with fury.yaml's, in case fury.yaml does not list it.
  const [opened] = useState(repo);
  // Plain words from the sidebar's search box; they narrow every page.
  const [search, setSearch] = useState("");
  // The dropdowns above the task list: status, priority and each label
  // group, by query key. Empty or missing means not narrowed.
  const [filters, setFilters] = useState<Record<string, string>>({});
  // The saved view (fury.yaml) the Tasks page shows, if any.
  const [view, setView] = useState("");
  // Status groups on the Tasks screen folded (true) or opened (false) by a
  // click on their band. Unclicked, Done and Dismissed start folded.
  const [folds, setFolds] = useState<Record<string, boolean>>({});
  const [selected, setSelected] = useState<string[]>([]);
  const [active, setActive] = useState("");
  const [editor, setEditor] = useState<Task | "new">();
  const searchBox = useRef<HTMLInputElement>(null);
  const inbox = page === "Inbox",
    prs = page === "Pull Requests";
  const config = useData<Config>("config");
  const cfg = config.data;
  const all = useData<Task[]>("tasks?q=is:open,closed", !prs);
  const pulls = useData<PR[]>(
    "prs" + (opened ? "?" + new URLSearchParams({ repo: opened }) : ""),
    prs,
    prInterval,
  );
  const views = cfg?.views ?? [];
  // What of the view's query the dropdowns cannot show; the rest is in
  // filters, set when the view was opened.
  const viewQuery = cfg
    ? fromView(views.find((v) => v.name === view)?.query ?? "", cfg).rest
    : "";
  const filtered = Object.values(filters).some(Boolean);
  // The Inbox has its own page, so Tasks leaves inbox tasks out unless a
  // saved view asks for a status itself.
  const q = [
    inbox ? "status:inbox" : filters.status ? "" : "is:open,closed",
    !inbox && !filters.status && !/(^|\s)-?status:/i.test(viewQuery)
      ? "-status:inbox"
      : "",
    viewQuery,
    ...Object.entries(filters)
      .filter(([k, v]) => v && !(inbox && k === "status"))
      .map(([k, v]) => `${k}:${v}`),
    ...words(search),
  ]
    .filter(Boolean)
    .join(" ");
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
  // A lone group has nothing to fold under, so it is always open.
  const folding = !inbox && groups.length > 1;
  const folded = (name: string) =>
    folding && (folds[name] ?? ["done", "dismissed"].includes(name));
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

  function navigate(name: string, saved = "") {
    setPage(name);
    setView(saved);
    const query = views.find((v) => v.name === saved)?.query;
    setFilters(query && cfg ? fromView(query, cfg).filters : {});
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
        editor ||
        e.altKey ||
        e.ctrlKey ||
        e.metaKey ||
        (e.target instanceof HTMLElement &&
          e.target.matches("input,select,textarea"))
      )
        return;
      if (e.key === "/") {
        searchBox.current?.focus();
        e.preventDefault();
        return;
      }
      if (prs) return;
      const i = current ? rows.indexOf(current) : 0;
      switch (e.key) {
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
  const data = prs ? (pulls.data ?? []) : (all.data ?? []);
  // PRs are searched here by title; tasks by the server, with the query.
  const scoped = data.filter(
    (t) =>
      (!repo || t.repo === repo) &&
      (!prs ||
        search
          .toLowerCase()
          .split(/\s+/)
          .every((w) => t.title.toLowerCase().includes(w))),
  );
  // The repository filter's choices, in a fixed order: fury.yaml's repos as
  // listed, then those of this page's tasks or PRs alphabetically, then the
  // one picked from the URL if nothing names it.
  const repos = [
    ...new Set([
      ...(cfg?.repos ?? []),
      ...data.map((t) => t.repo).sort(),
      repo,
    ]),
  ].filter(Boolean);
  const error =
    config.error ?? (prs ? pulls.error : tasks.error) ?? mutation.error;
  const busy = mutation.isPending;
  // Sidebar counts are of open work in every repository: open PRs, no done
  // or dismissed tasks. The repository filter narrows only the list it sits
  // above.
  const count = (name: string) =>
    name === "Pull Requests"
      ? pulls.data?.length
      : all.data?.filter((t) =>
          name === "Inbox"
            ? t.status === "inbox"
            : !["inbox", "done", "dismissed"].includes(t.status),
        ).length;
  const narrowed = () => {
    setSelected([]);
    setActive("");
  };
  const filter = (
    <RepoFilter
      repos={repos}
      value={repo}
      onChange={(r) => {
        setRepo(r);
        narrowed();
      }}
    />
  );
  const by = (key: string) => ({
    value: filters[key] ?? "",
    onChange: (v: string) => {
      setFilters((f) => ({ ...f, [key]: v }));
      narrowed();
    },
  });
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
          <label className="flex h-8 min-w-0 flex-1 cursor-text items-center gap-2 rounded-[7px] border border-line bg-panel px-3 text-[13px] text-mute focus-within:border-edge">
            <Icon d={icons.search} />
            <input
              ref={searchBox}
              type="search"
              aria-label="Search"
              placeholder="Search"
              value={search}
              onChange={(e) => {
                setSearch(e.target.value);
                narrowed();
              }}
              onKeyDown={(e) => {
                if (e.key === "Escape") e.currentTarget.blur();
              }}
              className="h-full min-w-0 flex-1 border-0 bg-transparent p-0 text-ink outline-none placeholder:text-mute"
            />
            {!search && <Kbd>/</Kbd>}
          </label>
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
            aria-current={page === name && !view}
            onClick={() => navigate(name)}
          >
            <Icon d={d} />
            <span className="flex-1">{name}</span>
            <span className="text-xs text-mute">{count(name)}</span>
          </button>
        ))}
        {views.length ? <h2 className={heading}>Views</h2> : null}
        {views.map((v) => (
          <button
            key={v.name}
            type="button"
            className={nav}
            title={v.query}
            aria-current={!inbox && !prs && view === v.name}
            onClick={() => navigate("Tasks", v.name)}
          >
            <Icon d={icons.view} />
            <span className="flex-1">{v.name}</span>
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
          items={scoped as PR[]}
          filter={filter}
          refresh={() => write("refresh", {})}
          searching={!!search.trim()}
          busy={busy || pulls.isFetching}
          loading={pulls.isPending}
        />
      ) : (
        <>
          <main className={css.list}>
            <header className={css.bar}>
              <h1 className={css.h1}>{view || page}</h1>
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
            <div className={css.filters}>
              {filter}
              {!inbox && (
                <Filter
                  label="Filter by status"
                  all="Any status"
                  options={statuses
                    .filter((s) => s !== "inbox")
                    .map((s) => [s, title(s)])}
                  {...by("status")}
                />
              )}
              {cfg && (
                <Filter
                  label="Filter by priority"
                  all="Any priority"
                  options={cfg.priorities.values.map((p) => [p, title(p)])}
                  {...by("priority")}
                />
              )}
              {cfg?.labels?.map((g) => (
                <Filter
                  key={g.name}
                  label={"Filter by " + g.name}
                  all={"Any " + g.name}
                  options={g.values.map((v) => v.name)}
                  {...by(g.name)}
                />
              ))}
              {filtered && (
                <button
                  type="button"
                  className="cursor-pointer border-0 bg-transparent p-0 text-xs text-mute hover:text-ink"
                  onClick={() => {
                    setFilters({});
                    narrowed();
                  }}
                >
                  Clear filters
                </button>
              )}
            </div>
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
                      folding
                        ? () => setFolds((f) => ({ ...f, [name]: !folded(name) }))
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
