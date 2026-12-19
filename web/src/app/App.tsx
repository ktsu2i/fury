import { useEffect, useState } from "react";
import { useConfig } from "../features/config/config";
import { PullRequestsPage } from "../features/prs/PullRequestsPage";
import { usePulls } from "../features/prs/pulls";
import { TaskEditor } from "../features/tasks/TaskEditor";
import { TasksPage } from "../features/tasks/TasksPage";
import { type Task, useAllTasks } from "../features/tasks/tasks";
import { RepoFilter } from "../ui/Filter";
import { parseRoute, routeURL } from "./route";
import { type Page, Sidebar } from "./Sidebar";
import { useLiveRefresh } from "./useLiveRefresh";
import { useWrite } from "./useWrite";

export function App() {
  const [page, setPage] = useState(() => parseRoute(location.pathname, location.search).page);
  const [q, setQ] = useState(() => parseRoute(location.pathname, location.search).q);
  // Counts the visits to a page, so each starts afresh.
  const [visit, setVisit] = useState(0);
  const [repo, setRepo] = useState(new URLSearchParams(location.search).get("repo") ?? "");
  const [opened] = useState(repo);
  const [search, setSearch] = useState("");
  const [editor, setEditor] = useState<Task | "new">();
  const prs = page === "Pull Requests";
  const config = useConfig();
  const cfg = config.data;
  const views = cfg?.views ?? [];
  const view = q ? (views.find((v) => v.query === q)?.name ?? "") : "";
  const all = useAllTasks(!prs);
  const pulls = usePulls(opened, prs);
  const { write, busy, error: writeError, reset } = useWrite();
  useLiveRefresh();

  function show(name: Page, query: string) {
    setPage(name);
    setQ(query);
    setVisit((v) => v + 1);
    reset();
  }
  function navigate(name: Page, query = "") {
    history.pushState(null, "", routeURL(name, query, location.search));
    show(name, query);
  }
  useEffect(() => {
    function back() {
      const route = parseRoute(location.pathname, location.search);
      show(route.page, route.q);
    }
    window.addEventListener("popstate", back);
    return () => window.removeEventListener("popstate", back);
  });
  function edit(task: Task | "new") {
    reset();
    setEditor(task);
  }
  const data = prs ? (pulls.data ?? []) : (all.data ?? []);
  const repos = [
    ...new Set([...(cfg?.repos ?? []), ...data.map((t) => t.repo).toSorted(), repo]),
  ].filter(Boolean);
  const counts = {
    Inbox: all.data?.filter((t) => t.status === "inbox").length,
    Tasks: all.data?.filter((t) => !["inbox", "done", "dismissed"].includes(t.status)).length,
    "Pull Requests": pulls.data?.length,
  };
  const shared = {
    repo,
    search,
    repoFilter: <RepoFilter repos={repos} value={repo} onChange={setRepo} />,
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
          // A query from the URL needs the config to split into filters.
          key={visit + (cfg ? "" : "-")}
          inbox={page === "Inbox"}
          heading={view || page}
          view={q}
          cfg={cfg}
          write={write}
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
