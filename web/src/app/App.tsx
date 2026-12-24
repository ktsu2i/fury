import { useEffect, useState } from "react";
import { useConfig } from "../features/config/config";
import { PullRequestsPage } from "../features/prs/PullRequestsPage";
import { usePulls } from "../features/prs/pulls";
import { TaskEditor } from "../features/tasks/TaskEditor";
import { TasksPage } from "../features/tasks/TasksPage";
import { type Task, useCounts } from "../features/tasks/tasks";
import { buildTerms, parseTerms } from "../features/tasks/query";
import { RepoFilter } from "../ui/Filter";
import { parseRoute, routeURL } from "./route";
import { type Page, Sidebar } from "./Sidebar";
import { useLiveRefresh } from "./useLiveRefresh";
import { useWrite } from "./useWrite";

export function App() {
  const [route] = useState(() => parseRoute(location.pathname, location.search));
  const [page, setPage] = useState(route.page);
  // The query of the page without the searched words, which keep their own
  // state so the search box keeps what is typed as typed.
  const [base, setBase] = useState(route.base);
  const [search, setSearch] = useState(route.search);
  // Counts the visits to a page, so each starts afresh.
  const [visit, setVisit] = useState(0);
  const [editor, setEditor] = useState<Task | "new">();
  const prs = page === "Pull Requests";
  const config = useConfig();
  const cfg = config.data;
  const views = cfg?.views ?? [];
  const terms = parseTerms(base, cfg);
  const repo = terms.repo;
  const [opened] = useState(repo);
  // The repository and the searched words carry over to every page, so they
  // do not tell one view from another.
  const viewKey = (query: string) => buildTerms({ ...parseTerms(query, cfg), repo: "" });
  const view =
    page === "Tasks" && base
      ? (views.find((v) => viewKey(v.query) === viewKey(base))?.name ?? "")
      : "";
  const all = useCounts(!prs);
  const pulls = usePulls(opened, prs);
  const { write, busy, saving, error: writeError, reset } = useWrite();
  useLiveRefresh();

  useEffect(() => {
    history.replaceState(null, "", routeURL(page, base, search));
  }, [page, base, search]);
  function show(name: Page, query: string, words: string) {
    setPage(name);
    setBase(query);
    setSearch(words);
    setVisit((v) => v + 1);
    reset();
  }
  function navigate(name: Page, query = "") {
    const next = parseTerms(query, cfg);
    const nextBase = buildTerms({ ...next, repo: next.repo || repo });
    history.pushState(null, "", routeURL(name, nextBase, search));
    show(name, nextBase, search);
  }
  useEffect(() => {
    function back() {
      const r = parseRoute(location.pathname, location.search);
      show(r.page, r.base, r.search);
    }
    window.addEventListener("popstate", back);
    return () => window.removeEventListener("popstate", back);
  });
  function edit(task: Task | "new") {
    reset();
    setEditor(task);
  }
  const used = prs ? (pulls.data ?? []).map((p) => p.repo) : Object.keys(all.data ?? {});
  const repos = [...new Set([...(cfg?.repos ?? []), ...used.toSorted(), repo])].filter(Boolean);
  // The server matches the repository case-insensitively; the PR list does not.
  const shown = all.data
    ? Object.entries(all.data)
        .filter(([r]) => !repo || r.toLowerCase() === repo.toLowerCase())
        .flatMap(([, byStatus]) => Object.entries(byStatus))
    : undefined;
  const count = (match: (status: string) => boolean) =>
    shown?.reduce((sum, [status, n]) => sum + (match(status) ? n : 0), 0);
  const counts = {
    Inbox: count((s) => s === "inbox"),
    Tasks: count((s) => !["inbox", "done", "dismissed"].includes(s)),
    "Pull Requests": pulls.data?.filter((p) => !repo || p.repo === repo).length,
  };
  const shared = {
    repo,
    search,
    repoFilter: (
      <RepoFilter
        repos={repos}
        value={repo}
        onChange={(r) => setBase(buildTerms({ ...terms, repo: r }))}
      />
    ),
    busy,
    editing: !!editor,
    error: config.error ?? writeError,
  };
  return (
    <div className="flex h-full flex-col overflow-auto lg:grid lg:grid-cols-[232px_minmax(0,1fr)_minmax(360px,520px)] lg:grid-rows-[minmax(0,1fr)] lg:overflow-hidden">
      <Sidebar
        page={page}
        view={view}
        views={views}
        counts={counts}
        search={search}
        onSearch={setSearch}
        onNew={() => edit("new")}
        onNavigate={navigate}
        editing={!!editor}
      />
      {prs ? (
        <PullRequestsPage {...shared} opened={opened} refresh={() => write("refresh", {})} />
      ) : (
        <TasksPage
          {...shared}
          key={visit}
          inbox={page === "Inbox"}
          heading={view || page}
          rest={terms.rest}
          filters={terms.filters}
          onFilters={(filters) => setBase(buildTerms({ ...terms, filters }))}
          cfg={cfg}
          write={write}
          saving={saving}
          onEdit={edit}
        />
      )}
      {editor && cfg && (
        <TaskEditor
          task={editor === "new" ? undefined : editor}
          cfg={{ ...cfg, repos }}
          repo={repo}
          busy={busy}
          write={write}
          error={writeError?.message}
          close={() => setEditor(undefined)}
        />
      )}
    </div>
  );
}
