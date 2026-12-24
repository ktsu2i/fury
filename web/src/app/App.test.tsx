import { act, render, screen, within, waitFor, fireEvent } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClientProvider, QueryClient } from "@tanstack/react-query";
import { it, expect, vi } from "vite-plus/test";
import { App } from "./App";

const config = {
  repos: ["org/app"],
  priorities: { default: "low", values: ["high", "low"] },
  labels: [{ name: "type", single: true, values: [{ name: "bug" }, { name: "test" }] }],
  views: [{ name: "Bugs", query: "type:bug" }],
};
const task = {
  id: "TASK-1",
  title: "Example",
  repo: "org/app",
  priority: "high",
  labels: ["type:bug"],
  body: "- [ ] do this",
  status: "inbox",
  revision: "abc",
  notes: "first",
  updated_at: new Date().toISOString(),
};
const another = {
  ...task,
  id: "TASK-2",
  title: "Next",
  labels: null,
  notes: "",
  updated_at: undefined,
};
const pr = {
  repo: "org/app",
  number: 1,
  title: "Release",
  body: "<!-- template -->\n\nShips **v2**",
  url: "https://github.com/org/app/pull/1",
  ci: "success",
  mergeable: "mergeable",
  group: "awaiting_review",
  review: "",
  created_at: "",
  updated_at: "",
};
const queued = {
  ...pr,
  number: 2,
  title: "Hotfix",
  body: " ",
  url: "https://github.com/org/app/pull/2",
  ci: "pending",
  group: "in_merge_queue",
  review: "approved",
};

function mount(tasks = [task, another]) {
  const events = new EventTarget();
  vi.stubGlobal(
    "EventSource",
    class {
      addEventListener = events.addEventListener.bind(events);
      close = vi.fn();
    },
  );
  Element.prototype.scrollIntoView = vi.fn();
  const state = {
    tasks,
    warnings: [] as string[],
    prs: [pr, queued],
    fail: false as boolean | "text" | "empty",
    gate: undefined as Promise<void> | undefined,
    detail: undefined as Promise<void> | undefined,
    lost: false,
  };
  const post = vi.fn();
  const fetch = vi.fn(async (path: string, opts?: RequestInit) => {
    if (opts) {
      post(path, await new Response(opts.body).json());
      await state.gate;
      if (state.fail === "text") return new Response("forbidden origin\n", { status: 403 });
      if (state.fail === "empty")
        return new Response("", { status: 502, statusText: "Bad Gateway" });
      if (state.fail) return Response.json({ error: "stale edit" }, { status: 409 });
      if (path === "/api/edit") return Response.json(state.tasks);
    }
    if (path === "/api/config") return Response.json(config);
    if (path.startsWith("/api/prs")) return Response.json(state.prs);
    if (path === "/api/counts") {
      const counts: Record<string, Record<string, number>> = {};
      for (const t of state.tasks) {
        const byStatus = (counts[t.repo] ??= {});
        byStatus[t.status] = (byStatus[t.status] ?? 0) + 1;
      }
      return Response.json(counts);
    }
    if (path.startsWith("/api/tasks/")) {
      await state.detail;
      const t = state.tasks.find((x) => "/api/tasks/" + x.id === path);
      return t && !state.lost
        ? Response.json(t)
        : Response.json({ error: "gone" }, { status: 404 });
    }
    return Response.json({ tasks: state.tasks, warnings: state.warnings });
  });
  vi.stubGlobal("fetch", fetch);
  render(
    <QueryClientProvider client={new QueryClient()}>
      <App />
    </QueryClientProvider>,
  );
  return { user: userEvent.setup(), post, events, state, fetch };
}
const button = (name: string | RegExp) => screen.getByRole("button", { name });
const key = (k: string) => fireEvent.keyDown(window, { key: k });
const selectKey = () => fireEvent.keyDown(window, { key: " ", shiftKey: true });
const undoKey = (init: object = {}, target: Element | Window = window) =>
  fireEvent.keyDown(target, { key: "z", metaKey: true, ...init });
const toast = () => within(screen.getByRole("status"));
it("fetches the body and notes only of the task it shows", async () => {
  const { user, state, fetch } = mount();
  await screen.findByText("Next");
  expect(fetch).not.toHaveBeenCalledWith(expect.stringContaining("/api/tasks/"), undefined);
  let release = () => {};
  state.detail = new Promise((r) => (release = r));
  key(" ");
  key("e");
  expect(within(screen.getByRole("dialog")).getByText("Loading…")).toBeVisible();
  release();
  expect(await screen.findByLabelText("Body")).toHaveValue(task.body);
  expect(fetch).toHaveBeenCalledWith("/api/tasks/TASK-1", undefined);
  await user.click(button("Cancel"));
  state.detail = undefined;
  state.lost = true;
  key("j");
  expect(await screen.findByText("gone")).toBeVisible();
  key("e");
  expect(await within(screen.getByRole("dialog")).findByRole("alert")).toHaveTextContent("gone");
});
it("triages a selection, supports keys and refreshes external edits", async () => {
  const { user, post, state, events, fetch } = mount();
  await screen.findByText("Next");
  key("j");
  expect(screen.queryByRole("article")).toBeNull();
  key("e");
  expect(screen.queryByRole("dialog")).toBeNull();
  key(" ");
  expect(screen.getByRole("heading", { name: "Next" })).toBeVisible();
  key("k");
  selectKey();
  expect(screen.getByLabelText("Select TASK-1")).toBeChecked();
  selectKey();
  expect(screen.getByLabelText("Select TASK-1")).not.toBeChecked();
  selectKey();
  key("Escape");
  expect(screen.getByLabelText("Select TASK-1")).not.toBeChecked();
  expect(screen.getByRole("article")).toBeVisible();
  key("Escape");
  expect(screen.queryByRole("article")).toBeNull();
  await user.click(screen.getByLabelText("Select TASK-2"));
  await user.click(button("Clear selection"));
  await user.click(button("Select all"));
  await user.selectOptions(screen.getAllByLabelText("Set status")[0]!, "todo");
  await waitFor(() =>
    expect(post).toHaveBeenCalledWith("/api/edit", {
      ids: ["TASK-1", "TASK-2"],
      revisions: { "TASK-1": "abc", "TASK-2": "abc" },
      status: "todo",
    }),
  );
  await screen.findByText("Select all");
  key("4");
  await waitFor(() =>
    expect(post).toHaveBeenLastCalledWith(
      "/api/edit",
      expect.objectContaining({ status: "in_review" }),
    ),
  );
  await waitFor(() => expect(toast().getByRole("button", { name: /Undo/ })).toBeEnabled());
  await user.click(button(/Next/));
  await user.click(button("Bugs"));
  expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent("Bugs");
  expect(button("Bugs")).toHaveAttribute("aria-current", "true");
  expect(screen.getByLabelText("Filter by type")).toHaveValue("bug");
  key("/");
  const search = screen.getByRole("searchbox");
  expect(search).toHaveFocus();
  await user.type(search, "auth");
  await waitFor(() =>
    expect(
      fetch.mock.calls.some(([path]) =>
        path.includes("is%3Aopen%2Cclosed+-status%3Ainbox+type%3Abug+%22auth%22"),
      ),
    ).toBe(true),
  );
  state.tasks = [];
  events.dispatchEvent(new Event("change"));
  await screen.findByText("No matching tasks");
  await user.clear(search);
  await user.click(button(/^Inbox/));
  await screen.findByText("Inbox is clear");
  key("2");
  key("k");
  selectKey();
  key("q");
});
it("creates, edits and annotates tasks", async () => {
  const { user, post, state } = mount();
  await screen.findByText("Next");
  await user.click(button(/New task/));
  const dialog = within(screen.getByRole("dialog"));
  await user.type(dialog.getByLabelText("Title"), "New title");
  await user.click(dialog.getByText("type:bug"));
  await user.click(dialog.getByText("type:test"));
  await user.click(dialog.getByText("type:test"));
  await user.click(dialog.getByLabelText("Body"));
  await user.keyboard("{Meta>}a{/Meta}{Enter}");
  expect(post).not.toHaveBeenCalled();
  fireEvent.keyDown(dialog.getByLabelText("Body"), {
    key: "Enter",
    metaKey: true,
    isComposing: true,
  });
  expect(post).not.toHaveBeenCalled();
  await user.keyboard("{Meta>}{Enter}{/Meta}");
  await waitFor(() =>
    expect(post).toHaveBeenCalledWith(
      "/api/create",
      expect.objectContaining({ title: "New title", labels: [] }),
    ),
  );
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  await user.click(button(/Example/));
  await user.click(button("Edit"));
  state.fail = true;
  await user.click(button(/Save changes/));
  await screen.findByText("stale edit");
  state.fail = false;
  await user.click(screen.getByLabelText("Body"));
  await user.keyboard("{Control>}{Enter}{/Control}");
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  key("e");
  await user.click(button("Cancel"));
  const ready = async () =>
    waitFor(() =>
      expect(
        within(screen.getByRole("article")).getByRole("button", { name: /Accept/ }),
      ).toBeEnabled(),
    );
  await user.click(within(screen.getByRole("article")).getByRole("checkbox"));
  await ready();
  expect(post).toHaveBeenLastCalledWith(
    "/api/edit",
    expect.objectContaining({ checklist: { line: 1, checked: true } }),
  );
  await user.selectOptions(screen.getByLabelText("Priority"), "low");
  await ready();
  await user.selectOptions(screen.getByLabelText("Set status"), "todo");
  await ready();
  expect(screen.queryByRole("button", { name: "type:test" })).toBeNull();
  await user.click(button("Edit labels"));
  await user.click(button("type:bug"));
  await ready();
  expect(post).toHaveBeenLastCalledWith(
    "/api/edit",
    expect.objectContaining({ remove: ["type:bug"] }),
  );
  await user.click(button("type:test"));
  await ready();
  await user.click(button("Done"));
  expect(screen.queryByRole("button", { name: "type:test" })).toBeNull();
  await user.click(button("Remove type:bug"));
  await ready();
  expect(post).toHaveBeenLastCalledWith(
    "/api/edit",
    expect.objectContaining({ remove: ["type:bug"] }),
  );
  await user.click(button(/Next/));
  expect(screen.getByText("No labels")).toBeVisible();
  await ready();
  await user.click(screen.getByLabelText("Note"));
  await user.keyboard("{Meta>}{Enter}{/Meta}");
  await user.type(screen.getByLabelText("Note"), "note");
  await user.keyboard("{Meta>}{Enter}{/Meta}");
  await ready();
  expect(post).toHaveBeenLastCalledWith("/api/edit", expect.objectContaining({ note: "note" }));
});
it("saves edits over external changes, asking before overwriting the title or body", async () => {
  const { user, post, state, events } = mount();
  await user.click(await screen.findByRole("button", { name: /Example/ }));
  const refresh = async (tasks: typeof state.tasks, text: string) => {
    state.tasks = tasks;
    events.dispatchEvent(new Event("change"));
    expect((await screen.findAllByText(text)).length).toBeGreaterThan(0);
  };
  await user.click(button("Edit"));
  await user.type(screen.getByLabelText("Title"), "!");
  await refresh([{ ...task, revision: "def", notes: "appended" }, another], "appended");
  await user.click(button(/Save changes/));
  await waitFor(() =>
    expect(post).toHaveBeenLastCalledWith("/api/edit", {
      ids: ["TASK-1"],
      revisions: { "TASK-1": "def" },
      title: "Example!",
      body: task.body,
    }),
  );
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  const renamed = { ...task, title: "Renamed", revision: "ghi", notes: "appended" };
  await refresh([renamed, another], "Renamed");
  await user.click(button("Edit"));
  await refresh([{ ...renamed, body: "changed", revision: "jkl" }, another], "changed");
  post.mockClear();
  await user.click(button(/Save changes/));
  expect(await screen.findByRole("alert")).toHaveTextContent("changed while you were editing");
  await refresh([{ ...renamed, body: "again", revision: "mno" }, another], "again");
  await user.click(button(/Overwrite/));
  expect(post).not.toHaveBeenCalled();
  await user.click(button(/Overwrite/));
  await waitFor(() =>
    expect(post).toHaveBeenLastCalledWith(
      "/api/edit",
      expect.objectContaining({ revisions: { "TASK-1": "mno" }, body: task.body }),
    ),
  );
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  await user.click(button("Edit"));
  await refresh([another], "Next");
  await user.click(button(/Save changes/));
  await waitFor(() =>
    expect(post).toHaveBeenLastCalledWith(
      "/api/edit",
      expect.objectContaining({ revisions: { "TASK-1": "mno" } }),
    ),
  );
});
it("shows PRs with an empty task tree and refreshes on request", async () => {
  const { state, user, post, fetch } = mount();
  state.tasks = [];
  await user.click(button(/Pull Requests/));
  await user.click(await screen.findByRole("button", { name: /Release/ }));
  expect(screen.getByRole("link")).toHaveAttribute("href", pr.url);
  expect(post).not.toHaveBeenCalled();
  expect(fetch).toHaveBeenCalledWith("/api/prs", undefined);
  await user.click(button(/Release/));
  await user.selectOptions(screen.getByLabelText("Repository"), "org/app");
  state.prs = [];
  await user.click(button(/Refresh from GitHub/));
  await screen.findByText("No open pull requests assigned to you");
  expect(post).toHaveBeenCalledWith("/api/refresh", {});
  key("j");
  expect(screen.queryByRole("article")).toBeNull();
});
it("asks for the PRs of the repository the page was opened on", async () => {
  history.replaceState(null, "", "/?q=repo:org/elsewhere");
  try {
    const { user, fetch, state } = mount();
    state.prs = [{ ...pr, repo: "org/elsewhere", title: "Elsewhere" }];
    await user.click(button(/Pull Requests/));
    await screen.findByRole("button", { name: /Elsewhere/ });
    expect(fetch).toHaveBeenCalledWith("/api/prs?repo=org%2Felsewhere", undefined);
  } finally {
    history.replaceState(null, "", "/");
  }
});
it("keeps the page, its filters and the search in the URL", async () => {
  history.replaceState(null, "", "/tasks?q=type:bug repo:org/app");
  const { user } = mount();
  await waitFor(() => expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent("Bugs"));
  expect(screen.getByLabelText("Filter by type")).toHaveValue("bug");
  expect(screen.getByLabelText("Repository")).toHaveValue("org/app");
  const url = () => decodeURIComponent(location.pathname + location.search).replaceAll("+", " ");
  await user.selectOptions(screen.getByLabelText("Filter by priority"), "high");
  expect(url()).toBe("/tasks?q=type:bug priority:high repo:org/app");
  expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent("Tasks");
  await user.type(screen.getByRole("searchbox"), "fix status:todo");
  expect(url()).toBe('/tasks?q=type:bug priority:high repo:org/app fix "status:todo"');
  await user.click(button(/Pull Requests/));
  expect(url()).toBe('/pulls?q=repo:org/app fix "status:todo"');
  await user.clear(screen.getByRole("searchbox"));
  await user.selectOptions(screen.getByLabelText("Repository"), "");
  expect(url()).toBe("/pulls");
  await user.click(button("Bugs"));
  expect(url()).toBe("/tasks?q=type:bug");
  await user.click(button(/^Tasks/));
  expect(url()).toBe("/tasks");
  act(() => history.back());
  await waitFor(() => expect(button("Bugs")).toHaveAttribute("aria-current", "true"));
  act(() => history.back());
  await waitFor(() => expect(button(/Pull Requests/)).toHaveAttribute("aria-current", "true"));
});
it("accepts and dismisses from the selection bar, the detail pane and keys", async () => {
  const { user, post } = mount();
  await screen.findByText("Next");
  const ready = async () =>
    waitFor(() => expect(toast().getByRole("button", { name: /Undo/ })).toBeEnabled());
  const last = (ids: string[], status: string) =>
    waitFor(() =>
      expect(post).toHaveBeenLastCalledWith("/api/edit", expect.objectContaining({ ids, status })),
    );
  const bar = () => within(screen.getByRole("toolbar"));
  await user.click(screen.getByLabelText("Select TASK-1"));
  await user.click(bar().getByRole("button", { name: /Accept/ }));
  await last(["TASK-1"], "todo");
  await ready();
  await user.click(screen.getByLabelText("Select TASK-2"));
  await user.click(bar().getByRole("button", { name: /Dismiss/ }));
  await last(["TASK-2"], "dismissed");
  await ready();
  await user.click(screen.getByLabelText("Select TASK-1"));
  await user.click(bar().getByRole("button", { name: /Clear/ }));
  expect(screen.queryByRole("toolbar")).toBeNull();
  await user.click(button(/Example/));
  const detail = within(screen.getByRole("article"));
  expect(detail.getByText(/Updated/)).toBeVisible();
  await user.click(detail.getByRole("button", { name: /Accept/ }));
  await last(["TASK-1"], "todo");
  await ready();
  await user.click(detail.getByRole("button", { name: /Dismiss/ }));
  await last(["TASK-1"], "dismissed");
  await ready();
  key("a");
  await last(["TASK-1"], "todo");
  await ready();
  key("x");
  await last(["TASK-1"], "dismissed");
});
it("shows plain-text server errors as they are", async () => {
  const { state } = mount();
  await screen.findByText("Next");
  state.fail = "text";
  key("a");
  expect(await screen.findByRole("alert")).toHaveTextContent("forbidden origin");
  state.fail = "empty";
  key(" ");
  await waitFor(() =>
    expect(
      within(screen.getByRole("article")).getByRole("button", { name: /Accept/ }),
    ).toBeEnabled(),
  );
  key("a");
  await screen.findByText("Bad Gateway");
});
it("folds done and dismissed tasks and restores them", async () => {
  const { user, post, state } = mount();
  state.tasks = [
    task,
    { ...another, status: "dismissed" },
    { ...task, id: "TASK-3", title: "Shipped", status: "done" },
  ];
  await screen.findByText("Example");
  await user.click(button(/^Tasks/));
  const band = (name: RegExp) =>
    screen.getAllByRole("button", { name }).find((b) => b.hasAttribute("aria-expanded"))!;
  await waitFor(() => expect(band(/Dismissed/)).toBeTruthy());
  const dismissed = band(/Dismissed/);
  expect(dismissed).toHaveAttribute("aria-expanded", "false");
  expect(screen.queryByText("Next")).toBeNull();
  await user.click(dismissed);
  await user.click(button(/Next/));
  await user.click(button("Restore to Inbox"));
  await waitFor(() =>
    expect(post).toHaveBeenLastCalledWith(
      "/api/edit",
      expect.objectContaining({ ids: ["TASK-2"], status: "inbox" }),
    ),
  );
  await waitFor(() =>
    expect(screen.getByRole("status")).toHaveTextContent("TASK-2 moved to Inbox"),
  );
  await waitFor(() => expect(toast().getByRole("button", { name: /Undo/ })).toBeEnabled());
  await user.click(band(/Dismissed/));
  expect(screen.queryByText("Next")).toBeNull();
  await user.click(band(/Done/));
  await user.click(button(/Shipped/));
  await user.click(button("Reopen"));
  await waitFor(() =>
    expect(post).toHaveBeenLastCalledWith(
      "/api/edit",
      expect.objectContaining({ ids: ["TASK-3"], status: "todo" }),
    ),
  );
  state.tasks = [{ ...another, status: "dismissed" }];
  await user.selectOptions(screen.getByLabelText("Filter by status"), "dismissed");
  await screen.findByRole("heading", { name: /Dismissed/ });
  expect(screen.queryAllByRole("button", { expanded: false, name: /Dismissed/ })).toHaveLength(0);
});
it("leaves inbox tasks to the Inbox and folds any status group", async () => {
  const { user, fetch, state, events } = mount();
  state.tasks = [
    { ...task, id: "TASK-3", title: "Planned", status: "todo" },
    { ...another, status: "in_progress" },
    { ...task, id: "TASK-4", title: "Shipped", status: "done" },
  ];
  await user.click(button(/^Tasks/));
  await waitFor(() =>
    expect(fetch).toHaveBeenLastCalledWith(
      "/api/tasks?" + new URLSearchParams({ q: "is:open,closed -status:inbox", repo: "" }),
      undefined,
    ),
  );
  events.dispatchEvent(new Event("change"));
  const nav = within(screen.getByRole("navigation"));
  await waitFor(() => expect(nav.getByRole("button", { name: /^Tasks/ })).toHaveTextContent("2"));
  const options = [...screen.getByLabelText<HTMLSelectElement>("Filter by status").options].map(
    (o) => o.value,
  );
  expect(options).not.toContain("inbox");
  const band = (name: RegExp) =>
    screen.getAllByRole("button", { name }).find((b) => b.hasAttribute("aria-expanded"))!;
  await waitFor(() => expect(band(/Todo/)).toHaveAttribute("aria-expanded", "true"));
  await user.click(band(/Todo/));
  expect(band(/Todo/)).toHaveAttribute("aria-expanded", "false");
  expect(screen.queryByRole("button", { name: /Planned/ })).toBeNull();
  expect(button(/Next/)).toBeVisible();
  await user.click(band(/Todo/));
  await screen.findByRole("button", { name: /Planned/ });
  // A group left alone is open, with nothing to fold it under.
  await user.click(band(/Todo/));
  state.tasks = [{ ...task, id: "TASK-3", title: "Planned", status: "todo" }];
  await user.selectOptions(screen.getByLabelText("Filter by status"), "todo");
  await waitFor(() =>
    expect(
      screen
        .queryAllByRole("button", { name: /Todo/ })
        .filter((b) => b.hasAttribute("aria-expanded")),
    ).toHaveLength(0),
  );
});
it("stacks a row's labels once there are three of them", async () => {
  const { state, events } = mount();
  await screen.findByText("Next");
  state.tasks = [
    task,
    { ...task, id: "TASK-2", title: "Next", labels: ["type:bug", "type:test", "area:web"] },
  ];
  events.dispatchEvent(new Event("change"));
  const stack = (await screen.findByText("area:web")).parentElement!;
  expect(stack).toHaveClass("flex-col");
  const row = screen.getByText("Example").closest("button")!;
  expect(within(row).getByText("type:bug").parentElement).not.toHaveClass("flex-col");
});
it("filters each list and its sidebar count by repository from above it", async () => {
  const { user, state, events, fetch } = mount();
  await screen.findByText("Next");
  state.tasks = [
    { ...task, repo: "org/web" },
    { ...another, repo: "org/api" },
  ];
  state.prs = [{ ...pr, repo: "org/cli" }];
  events.dispatchEvent(new Event("change"));
  const nav = within(screen.getByRole("navigation"));
  expect(nav.queryByText(/org\//)).toBeNull();
  const filter = () => screen.getByLabelText<HTMLSelectElement>("Repository");
  const choices = () => [...filter().options].map((o) => o.textContent);
  await waitFor(() =>
    expect(choices()).toEqual(["All repositories", "org/app", "org/api", "org/web"]),
  );
  await user.selectOptions(filter(), "org/web");
  await waitFor(() =>
    expect(fetch).toHaveBeenCalledWith("/api/tasks?q=status%3Ainbox&repo=org%2Fweb", undefined),
  );
  expect(choices()).toEqual(["All repositories", "org/app", "org/api", "org/web"]);
  expect(nav.getByRole("button", { name: /^Inbox/ })).toHaveTextContent("1");
  await user.selectOptions(filter(), "");
  expect(nav.getByRole("button", { name: /^Inbox/ })).toHaveTextContent("2");
  await user.click(button(/Pull Requests/));
  await screen.findByRole("button", { name: /Release/ });
  expect(choices()).toEqual(["All repositories", "org/app", "org/cli"]);
  expect(nav.getByRole("button", { name: /^Pull Requests/ })).toHaveTextContent("1");
  await user.selectOptions(filter(), "org/app");
  expect(nav.getByRole("button", { name: /^Pull Requests/ })).toHaveTextContent("0");
});
it("orders PR groups and counts every open PR", async () => {
  const { user, state } = mount();
  const at = (n: number, group: string) => ({
    ...pr,
    number: n,
    title: "PR " + n,
    url: pr.url.replace(/1$/, String(n)),
    group,
  });
  state.prs = [
    at(5, "in_merge_queue"),
    { ...at(6, "unknown"), ci: "none" },
    { ...at(8, "draft"), mergeable: "conflicting" },
    at(9, "ready_to_merge"),
  ];
  await user.click(button(/Pull Requests/));
  const bands = () => screen.getAllByRole("heading", { level: 3 }).map((h) => h.textContent);
  await waitFor(() =>
    expect(bands()).toEqual(["Draft1", "Ready to Merge1", "In Merge Queue1", "Unknown1"]),
  );
  expect(screen.getByRole("heading", { level: 1 }).nextSibling).toHaveTextContent("4");
  expect(screen.getByRole("button", { name: /^Pull Requests/ })).toHaveTextContent("4");
  key(" ");
  expect(screen.getByRole("heading", { level: 2, name: "PR 8" })).toBeVisible();
  expect(button(/PR 8/)).toHaveTextContent("conflicting");
  expect(button(/PR 9/)).not.toHaveTextContent("conflicting");
  const scroll = vi.fn();
  Element.prototype.scrollIntoView = scroll;
  const shown = () =>
    within(screen.getByRole("article")).getByRole("heading", { level: 2 }).textContent;
  key("j");
  expect(shown()).toBe("PR 9");
  expect(button(/PR 9/)).toHaveAttribute("aria-current", "true");
  expect(scroll).toHaveBeenCalledWith({ block: "nearest" });
  key("ArrowDown");
  key("j");
  key("j");
  expect(shown()).toBe("PR 6");
  key("k");
  expect(shown()).toBe("PR 5");
  key("ArrowUp");
  expect(shown()).toBe("PR 9");
  await user.click(button(/PR 5/));
  expect(screen.getByRole("heading", { level: 2, name: "PR 5" })).toBeVisible();
  expect(screen.getByText("In Merge Queue", { selector: "span" })).toBeVisible();
});
it("narrows tasks with filter dropdowns and searches plain words", async () => {
  const { user, fetch, state, post } = mount();
  await screen.findByText("Next");
  const asked = (q: string) =>
    waitFor(() =>
      expect(fetch).toHaveBeenLastCalledWith(
        "/api/tasks?" + new URLSearchParams({ q, repo: "" }),
        undefined,
      ),
    );
  // The Inbox is all one status, so it has no status filter.
  expect(screen.queryByLabelText("Filter by status")).toBeNull();
  await user.selectOptions(screen.getByLabelText("Filter by type"), "bug");
  await asked("status:inbox type:bug");
  expect(screen.queryByText("Inbox is clear")).toBeNull();
  await user.click(button(/^Tasks/));
  expect(screen.getByLabelText("Filter by type")).toHaveValue("");
  await user.selectOptions(screen.getByLabelText("Filter by status"), "todo");
  await user.selectOptions(screen.getByLabelText("Filter by priority"), "high");
  await asked("status:todo priority:high");
  await user.type(screen.getByRole("searchbox"), 'refresh status:done -x "');
  await asked('status:todo priority:high "refresh" "status:done" "-x"');
  await user.click(button("Clear filters"));
  await asked('is:open,closed -status:inbox "refresh" "status:done" "-x"');
  expect(screen.queryByRole("button", { name: "Clear filters" })).toBeNull();
  state.prs = [pr, { ...pr, number: 3, title: "Refresh tokens", url: pr.url + "3" }];
  await user.click(button(/Pull Requests/));
  const search = screen.getByRole("searchbox");
  await screen.findByText("No pull requests match the search");
  await user.clear(search);
  await screen.findByRole("button", { name: /Release/ });
  await user.type(search, "TOKENS");
  await screen.findByRole("button", { name: /Refresh tokens/ });
  expect(screen.queryByText("Release")).toBeNull();
  await user.keyboard("{Escape}");
  expect(search).not.toHaveFocus();
  key("a");
  expect(post).not.toHaveBeenCalled();
  key("/");
  expect(search).toHaveFocus();
});
it("opens the detail pane from a row and closes it", async () => {
  const { user } = mount();
  await screen.findByText("Next");
  expect(screen.queryByRole("article")).toBeNull();
  await user.click(button(/Next/));
  expect(screen.getByRole("heading", { level: 2, name: "Next" })).toBeVisible();
  key(" ");
  expect(screen.queryByRole("article")).toBeNull();
  key(" ");
  expect(screen.getByRole("heading", { level: 2, name: "Next" })).toBeVisible();
  await user.selectOptions(screen.getByLabelText("Filter by type"), "bug");
  expect(screen.queryByRole("article")).toBeNull();
  await user.click(button(/Next/));
  await user.type(screen.getByRole("searchbox"), "x");
  expect(screen.queryByRole("article")).toBeNull();
});
it("sorts the pull requests of each group and remembers the order", async () => {
  const { user, state } = mount();
  state.prs = [
    { ...pr, number: 10, title: "Beta", url: pr.url + "0", updated_at: "2026-01-02T00:00:00Z" },
    { ...pr, number: 3, title: "Alpha", url: pr.url + "3", updated_at: "2026-01-03T00:00:00Z" },
    { ...pr, number: 7, title: "Gamma", url: pr.url + "7", updated_at: "2026-01-01T00:00:00Z" },
  ];
  const order = () =>
    within(screen.getByRole("main"))
      .getAllByText(/^#\d+$/)
      .map((e) => e.textContent);
  try {
    await user.click(button(/Pull Requests/));
    await screen.findByText("Gamma");
    expect(screen.getByLabelText("Sort by")).toHaveValue("updated");
    expect(order()).toEqual(["#3", "#10", "#7"]);
    await user.selectOptions(screen.getByLabelText("Sort by"), "number");
    expect(order()).toEqual(["#3", "#7", "#10"]);
    await user.click(button("Ascending"));
    expect(order()).toEqual(["#10", "#7", "#3"]);
    expect(localStorage.getItem("fury.prSort")).toBe("number:desc");
    expect(localStorage.getItem("fury.sort")).toBeNull();
  } finally {
    localStorage.clear();
  }
});
it("opens the current pull request on GitHub with o", async () => {
  const { user, state } = mount();
  const open = vi.spyOn(window, "open").mockReturnValue(null);
  try {
    const next = { ...pr, number: 3, title: "Second", url: pr.url + "3" };
    state.prs = [pr, next];
    await user.click(button(/Pull Requests/));
    await screen.findByRole("button", { name: /Second/ });
    await user.click(button(/Second/));
    key("o");
    expect(open).toHaveBeenCalledExactlyOnceWith(next.url, "_blank", "noreferrer");
    fireEvent.keyDown(window, { key: "o", repeat: true });
    fireEvent.keyDown(window, { key: "o", metaKey: true });
    await user.type(screen.getByRole("searchbox"), "nomatch");
    await screen.findByText("No pull requests match the search");
    key("o");
    expect(open).toHaveBeenCalledOnce();
  } finally {
    open.mockRestore();
  }
});
it("hides the PR detail pane until asked for it", async () => {
  const { user } = mount();
  await user.click(button(/Pull Requests/));
  await screen.findByRole("button", { name: /Release/ });
  expect(screen.queryByRole("article")).toBeNull();
  key(" ");
  expect(screen.getByRole("heading", { level: 2, name: "Release" })).toBeVisible();
  expect(screen.getByText("v2", { selector: "strong" })).toBeVisible();
  expect(screen.getByRole("article")).not.toHaveTextContent("template");
  key(" ");
  expect(screen.queryByRole("article")).toBeNull();
  await user.click(button(/Hotfix/));
  expect(screen.getByRole("heading", { level: 2, name: "Hotfix" })).toBeVisible();
  expect(screen.getByText("No description provided.")).toBeVisible();
  key("Escape");
  expect(screen.queryByRole("article")).toBeNull();
  key("j");
  expect(screen.queryByRole("article")).toBeNull();
  fireEvent.keyDown(window, { key: " ", metaKey: true });
  expect(screen.queryByRole("article")).toBeNull();
  await user.click(button(/New task/));
  key(" ");
  expect(screen.queryByRole("article")).toBeNull();
});
it("sorts the rows of each group and remembers the order", async () => {
  const { user, state } = mount();
  state.tasks = [
    { ...task, id: "TASK-10", title: "beta", priority: "low" },
    { ...task, id: "TASK-2", title: "Alpha", priority: "other" },
    { ...another, id: "TASK-9", title: "gamma" },
  ];
  const order = () =>
    within(screen.getByRole("main"))
      .getAllByText(/^TASK-\d+$/)
      .map((e) => e.textContent);
  try {
    await screen.findByText("Next");
    await user.click(button(/^Tasks/));
    await screen.findByText("gamma");
    expect(screen.getByLabelText("Sort by")).toHaveValue("updated");
    expect(button("Descending")).toBeVisible();
    await user.selectOptions(screen.getByLabelText("Sort by"), "id");
    expect(order()).toEqual(["TASK-2", "TASK-9", "TASK-10"]);
    await user.click(button("Ascending"));
    expect(order()).toEqual(["TASK-10", "TASK-9", "TASK-2"]);
    expect(localStorage.getItem("fury.sort")).toBe("id:desc");
    await user.click(
      within(screen.getByRole("navigation")).getByRole("button", { name: /^Inbox/ }),
    );
    await screen.findByText("gamma");
    expect(screen.getByLabelText("Sort by")).toHaveValue("id");
    // Rows are ordered within their group: TASK-9, undated, is Earlier.
    expect(order()).toEqual(["TASK-10", "TASK-2", "TASK-9"]);
  } finally {
    localStorage.clear();
  }
});

it("switches the theme from the sidebar", async () => {
  const { user } = mount();
  try {
    await user.click(screen.getByRole("button", { name: "Theme: Light" }));
    expect(document.documentElement.dataset.theme).toBe("dark");
    expect(screen.getByRole("button", { name: "Theme: Dark" })).toBeVisible();
  } finally {
    localStorage.clear();
    delete document.documentElement.dataset.theme;
  }
});

it("lists the tasks it can read and names the files it skipped", async () => {
  const { state, events } = mount();
  await screen.findByText("Next");
  state.warnings = ["tasks/broken.md: expected YAML between --- lines"];
  events.dispatchEvent(new Event("change"));
  const status = await screen.findByRole("status");
  expect(status).toHaveTextContent("Skipped a file fury cannot read");
  expect(status).toHaveTextContent("tasks/broken.md");
  expect(screen.getByText("Next")).toBeVisible();
  state.warnings.push("tasks/other.md: invalid id");
  events.dispatchEvent(new Event("change"));
  await screen.findByText(/Skipped 2 files/);
});
it("refetches once for a write, ignoring the change events it causes", async () => {
  const { user, events, state, fetch } = mount();
  await screen.findByText("Next");
  const lists = () =>
    fetch.mock.calls.filter(([path, opts]) => !opts && path.startsWith("/api/tasks?")).length;
  const before = lists();
  let release!: () => void;
  state.gate = new Promise((r) => (release = r));
  await user.click(button("Select all"));
  key("a");
  await screen.findByText("Inbox is clear");
  events.dispatchEvent(new Event("change"));
  events.dispatchEvent(new Event("change"));
  state.gate = undefined;
  release();
  await screen.findByText("Next");
  expect(lists()).toBe(before + 1);
  events.dispatchEvent(new Event("change"));
  await waitFor(() => expect(lists()).toBe(before + 2));
});
it("shows status changes at once and saves them in order", async () => {
  const { post, state, fetch } = mount();
  await screen.findByText("Next");
  const lists = () =>
    fetch.mock.calls.filter(([path, opts]) => !opts && path.startsWith("/api/tasks?")).length;
  const before = lists();
  const leaving = () => !window.dispatchEvent(new Event("beforeunload", { cancelable: true }));
  expect(leaving()).toBe(false);
  let release!: () => void;
  state.gate = new Promise((r) => (release = r));
  key("a");
  await waitFor(() => expect(screen.queryByText("Example")).toBeNull());
  expect(button(/^Inbox/)).toHaveTextContent("1");
  expect(button(/^Tasks/)).toHaveTextContent("1");
  key("x");
  await screen.findByText("Inbox is clear");
  expect(leaving()).toBe(true);
  expect(post).toHaveBeenCalledTimes(1);
  state.tasks = [];
  release();
  await waitFor(() => expect(post).toHaveBeenCalledTimes(2));
  expect(post).toHaveBeenNthCalledWith(
    1,
    "/api/edit",
    expect.objectContaining({ ids: ["TASK-1"], status: "todo" }),
  );
  expect(post).toHaveBeenNthCalledWith(
    2,
    "/api/edit",
    expect.objectContaining({ ids: ["TASK-2"], status: "dismissed" }),
  );
  await waitFor(() => expect(leaving()).toBe(false));
  expect(lists()).toBe(before + 1);
});
it("saves a queued edit on top of the revision the one before it made", async () => {
  const { user, post, state } = mount();
  await screen.findByText("Next");
  await user.click(button(/Example/));
  let release!: () => void;
  state.gate = new Promise((r) => (release = r));
  const priority = screen.getByLabelText("Priority");
  await user.selectOptions(priority, "low");
  await user.selectOptions(priority, "low");
  key("a");
  await waitFor(() => expect(screen.queryByLabelText("Select TASK-1")).toBeNull());
  expect(post).toHaveBeenCalledTimes(1);
  state.tasks = [{ ...task, revision: "def" }, another];
  release();
  await waitFor(() =>
    expect(post).toHaveBeenLastCalledWith("/api/edit", {
      ids: ["TASK-1"],
      revisions: { "TASK-1": "def" },
      status: "todo",
    }),
  );
});
it("brings a task back when its status change is not saved", async () => {
  const { state } = mount();
  await screen.findByText("Next");
  let release!: () => void;
  state.gate = new Promise((r) => (release = r));
  state.fail = true;
  selectKey();
  key("a");
  await waitFor(() => expect(screen.queryByText("Example")).toBeNull());
  release();
  expect(await screen.findByLabelText("Select TASK-1")).toBeChecked();
  expect(screen.getByRole("alert")).toHaveTextContent("stale edit");
  expect(screen.queryByRole("status")).toBeNull();
});
it("undoes the last status change from the toast or with Cmd+Z", async () => {
  const { user, post, state } = mount([task, { ...another, status: "todo" }]);
  await screen.findByText("Next");
  undoKey();
  expect(post).not.toHaveBeenCalled();
  await user.click(button("Select all"));
  key("x");
  await waitFor(() =>
    expect(screen.getByRole("status")).toHaveTextContent("2 tasks moved to Dismissed"),
  );
  const undo = () => toast().getByRole("button", { name: /Undo/ });
  await waitFor(() => expect(undo()).toBeEnabled());
  undoKey({}, screen.getByRole("searchbox"));
  undoKey({ shiftKey: true });
  undoKey({ altKey: true });
  undoKey({ metaKey: false });
  expect(post).toHaveBeenCalledTimes(1);
  undoKey({ metaKey: false, ctrlKey: true });
  await waitFor(() =>
    expect(post).toHaveBeenLastCalledWith("/api/edit", { ids: ["TASK-2"], status: "todo" }),
  );
  expect(post).toHaveBeenCalledWith("/api/edit", { ids: ["TASK-1"], status: "inbox" });
  expect(screen.queryByRole("status")).toBeNull();
  key("x");
  await waitFor(() => expect(undo()).toBeEnabled());
  await user.click(undo());
  await waitFor(() =>
    expect(post).toHaveBeenLastCalledWith("/api/edit", { ids: ["TASK-1"], status: "inbox" }),
  );
  key("x");
  await waitFor(() => expect(undo()).toBeEnabled());
  let release!: () => void;
  state.gate = new Promise((r) => (release = r));
  key(" ");
  await user.selectOptions(screen.getByLabelText("Priority"), "low");
  await waitFor(() => expect(undo()).toBeDisabled());
  const calls = post.mock.calls.length;
  undoKey();
  expect(post).toHaveBeenCalledTimes(calls);
  state.gate = undefined;
  release();
  await waitFor(() => expect(undo()).toBeEnabled());
  // jsdom has no AnimationEvent, so React listens for the prefixed name.
  fireEvent(screen.getByTestId("countdown"), new Event("webkitAnimationEnd", { bubbles: true }));
  expect(screen.queryByRole("status")).toBeNull();
  undoKey();
  expect(post).toHaveBeenCalledTimes(calls);
});
it("moves on to the task below one that leaves the list, and back on undo", async () => {
  const tasks = [
    { ...task, title: "Task 1" },
    { ...task, id: "TASK-2", title: "Task 2" },
    { ...task, id: "TASK-3", title: "Task 3" },
    { ...task, id: "TASK-4", title: "Task 4" },
  ];
  const { user, state } = mount(tasks);
  const current = (id: string) =>
    waitFor(() =>
      expect(document.querySelector("main [id][aria-current=true]")).toHaveAttribute("id", id),
    );
  await screen.findByText("Task 4");

  key("j");
  key(" ");
  state.tasks = tasks.filter((t) => t.id !== "TASK-2");
  await user.click(button(/^Accept/));
  await current("TASK-3");
  expect(screen.getByRole("heading", { name: "Task 3" })).toBeVisible();

  await screen.findByText(/moved to/);
  state.tasks = tasks;
  undoKey();
  await current("TASK-2");

  // The rows right below are leaving too, so the one above takes over.
  await user.click(screen.getByLabelText("Select TASK-2"));
  await user.click(screen.getByLabelText("Select TASK-3"));
  await user.click(screen.getByLabelText("Select TASK-4"));
  state.tasks = tasks.slice(0, 1);
  key("x");
  await current("TASK-1");
  key("a");
  state.tasks = [];
  expect(await screen.findByText("Inbox is clear")).toBeVisible();
});
