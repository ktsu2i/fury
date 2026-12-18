import { useEffect, useRef, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  type Config,
  type Task,
  type PR,
  type Write,
  request,
  patch,
  readable,
  statuses,
} from "./api";
import { Detail, Editor, Status } from "./tasks";
import { PullRequests } from "./prs";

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
  const [closed, setClosed] = useState(false);
  const [selected, setSelected] = useState<string[]>([]);
  const [active, setActive] = useState("");
  const [editor, setEditor] = useState<Task | "new">();
  const search = useRef<HTMLInputElement>(null);
  const inbox = page === "Inbox",
    prs = page === "Pull requests";
  const config = useData<Config>("config");
  const cfg = config.data;
  const all = useData<Task[]>("tasks?q=is:open,closed", !prs);
  const pulls = useData<PR[]>("prs", prs);
  const q = [inbox ? "status:inbox" : closed ? "is:open,closed" : "", query]
    .join(" ")
    .trim();
  const tasks = useData<Task[]>(
    "tasks?" + new URLSearchParams({ q, repo }),
    !prs,
  );
  const rows = tasks.data ?? [];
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
    setClosed(false);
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
  const scoped = data.filter((t) => !repo || t.repo === repo);
  const repos = [
    ...new Set([repo, ...(cfg?.repos ?? []), ...data.map((t) => t.repo)]),
  ].filter(Boolean);
  const error =
    config.error ?? (prs ? pulls.error : tasks.error) ?? mutation.error;
  const busy = mutation.isPending;
  return (
    <div className="layout">
      <nav>
        <div className="brand">
          <img width="24" src="/favicon.svg" alt="" />
          fury
        </div>
        <button
          className="primary"
          onClick={() => {
            mutation.reset();
            setEditor("new");
          }}
        >
          ＋ New task
        </button>
        {["Inbox", "Tasks", "Pull requests"].map((name) => (
          <button
            key={name}
            aria-current={page === name}
            onClick={() => navigate(name)}
          >
            {name}
            <small>
              {name === "Pull requests"
                ? pulls.data?.filter((p) => !repo || p.repo === repo).length
                : all.data?.filter(
                    (t) =>
                      (!repo || t.repo === repo) &&
                      (name === "Inbox"
                        ? t.status === "inbox"
                        : !["done", "dismissed"].includes(t.status)),
                  ).length}
            </small>
          </button>
        ))}
        {cfg?.views?.length ? <h3>Views</h3> : null}
        {cfg?.views?.map((v) => (
          <button key={v.name} onClick={() => navigate("Tasks", v.query)}>
            {v.name}
          </button>
        ))}
        <h3>Repositories</h3>
        {["", ...repos].map((r) => (
          <button
            key={r}
            aria-current={repo === r}
            onClick={() => {
              setRepo(r);
              setSelected([]);
              setActive("");
            }}
          >
            {r || "All repositories"}
            <small>
              {r ? data.filter((t) => t.repo === r).length : data.length}
            </small>
          </button>
        ))}
        {!prs && (
          <small className="keys">
            J / K · Navigate
            <br />
            Space · Select in Inbox
            <br />/ · Search　 U · Undo
            <br />
            {statuses.map((s, i) => (
              <span key={s}>
                {i + 1} · {readable(s)}
                <br />
              </span>
            ))}
          </small>
        )}
      </nav>
      {error && !editor && (
        <div className="notice" role="alert">
          {error.message}
        </div>
      )}
      {prs ? (
        <PullRequests
          items={scoped as PR[]}
          sync={() => write("sync", { repo })}
          busy={busy}
        />
      ) : (
        <>
          <main>
            <header>
              <h1>
                {page} <small>{rows.length}</small>
              </h1>
              <button disabled={busy} onClick={() => write("undo", {})}>
                ↶ Undo
              </button>
            </header>
            <input
              ref={search}
              type="search"
              aria-label="Search"
              placeholder="Search tasks or filter by status:todo …"
              value={query}
              onChange={(e) => {
                setQuery(e.target.value);
                setSelected([]);
              }}
            />
            {inbox ? (
              <div className="cluster">
                <button
                  onClick={() =>
                    setSelected(batch.length ? [] : rows.map((t) => t.id))
                  }
                >
                  {batch.length ? "Clear selection" : "Select all"}
                </button>
                {batch.length > 0 && (
                  <>
                    <small>{batch.length} selected</small>
                    <Status onChange={changeStatus} />
                  </>
                )}
              </div>
            ) : (
              <label className="cluster">
                <input
                  type="checkbox"
                  checked={closed}
                  onChange={(e) => setClosed(e.target.checked)}
                />
                Include done and dismissed
              </label>
            )}
            {!rows.length && !tasks.error && (
              <p className="empty">
                {tasks.isPending
                  ? "Loading…"
                  : inbox && !query
                    ? "Inbox is clear"
                    : "No matching tasks"}
              </p>
            )}
            {rows.map((t) => (
              <div
                key={t.id}
                id={t.id}
                className="item"
                aria-current={current === t}
              >
                {inbox && (
                  <input
                    type="checkbox"
                    aria-label={"Select " + t.id}
                    checked={selected.includes(t.id)}
                    onChange={() => toggle(t.id)}
                  />
                )}
                <button className="row" onClick={() => setActive(t.id)}>
                  <small>
                    {t.id}　{t.repo}
                  </small>
                  <strong>{t.title}</strong>
                  <small>
                    <span data-priority={t.priority}>{t.priority}</span> ·{" "}
                    {readable(t.status)}　{t.labels?.join("　")}
                  </small>
                </button>
              </div>
            ))}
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
