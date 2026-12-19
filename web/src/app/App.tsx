import { useState } from "react";
import { useConfig } from "../features/config/config";
import { PullRequestsPage } from "../features/prs/PullRequestsPage";
import { usePulls } from "../features/prs/pulls";
import { TaskEditor } from "../features/tasks/TaskEditor";
import { TasksPage } from "../features/tasks/TasksPage";
import { type Task, useAllTasks } from "../features/tasks/tasks";
import { RepoFilter } from "../ui/Filter";
import { type Page, Sidebar } from "./Sidebar";
import { useLiveRefresh } from "./useLiveRefresh";
import { useWrite } from "./useWrite";

const detailsKey = "fury.details";

/**
 * The page frame: the sidebar, the page it opens and the task editor. It
 * keeps only what every page shares: the repository and the search.
 */
export function App() {
  const [page, setPage] = useState<Page>("Inbox");
  // The saved view (fury.yaml) the Tasks page shows, if any.
  const [view, setView] = useState("");
  // Counts the visits to a page, so each starts afresh.
  const [visit, setVisit] = useState(0);
  const [repo, setRepo] = useState(new URLSearchParams(location.search).get("repo") ?? "");
  // The repository the page was opened on; see usePulls.
  const [opened] = useState(repo);
  // Plain words from the sidebar's search box; they narrow every page.
  const [search, setSearch] = useState("");
  const [editor, setEditor] = useState<Task | "new">();
  // Whether the task pages show the current task beside the list. Hiding it
  // gives long titles the room; the choice is kept across visits and reloads.
  const [details, setDetails] = useState(() => localStorage.getItem(detailsKey) !== "hidden");
  const prs = page === "Pull Requests";
  const config = useConfig();
  const cfg = config.data;
  const views = cfg?.views ?? [];
  const all = useAllTasks(!prs);
  const pulls = usePulls(opened, prs);
  const { write, busy, error: writeError, reset } = useWrite();
  useLiveRefresh();

  function navigate(name: Page, saved = "") {
    setPage(name);
    setView(saved);
    setVisit((v) => v + 1);
    reset();
  }
  function toggleDetails() {
    localStorage.setItem(detailsKey, details ? "hidden" : "shown");
    setDetails(!details);
  }
  function edit(task: Task | "new") {
    reset();
    setEditor(task);
  }
  const data = prs ? (pulls.data ?? []) : (all.data ?? []);
  // The repository filter's choices, in a fixed order: fury.yaml's repos as
  // listed, then those of this page's tasks or PRs alphabetically, then the
  // one picked from the URL if nothing names it.
  const repos = [
    ...new Set([...(cfg?.repos ?? []), ...data.map((t) => t.repo).toSorted(), repo]),
  ].filter(Boolean);
  // Sidebar counts are of open work in every repository: open PRs, no done
  // or dismissed tasks. The repository filter narrows only the list it sits
  // above.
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
          key={visit}
          inbox={page === "Inbox"}
          heading={view || page}
          view={views.find((v) => v.name === view)?.query ?? ""}
          cfg={cfg}
          write={write}
          details={details}
          onDetails={toggleDetails}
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
