import {
  render,
  screen,
  within,
  waitFor,
  fireEvent,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClientProvider, QueryClient } from "@tanstack/react-query";
import { it, expect, vi } from "vitest";
import { App } from "./app";

const config = {
  repos: ["org/app"],
  priorities: { default: "low", values: ["high", "low"] },
  labels: [
    { name: "type", single: true, values: [{ name: "bug" }, { name: "test" }] },
  ],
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
  url: "https://github.com/org/app/pull/1",
  ci: "success",
  mergeable: "mergeable",
  group: "needs_my_review",
  review: "",
};
const merged = {
  ...pr,
  number: 2,
  title: "Hotfix",
  url: "https://github.com/org/app/pull/2",
  ci: "none",
  group: "merged",
  review: "approved",
};

function mount() {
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
    tasks: [task, another],
    prs: [pr, merged],
    fail: false as boolean | "text" | "empty",
  };
  const post = vi.fn();
  const fetch = vi.fn(async (path: string, opts?: RequestInit) => {
    if (opts) {
      post(path, JSON.parse(String(opts.body)));
      if (state.fail === "text")
        return new Response("forbidden origin\n", { status: 403 });
      if (state.fail === "empty")
        return new Response("", { status: 502, statusText: "Bad Gateway" });
      if (state.fail)
        return Response.json({ error: "stale edit" }, { status: 409 });
    }
    return Response.json(
      path === "/api/config"
        ? config
        : path === "/api/prs"
          ? state.prs
          : state.tasks,
    );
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
const key = (key: string) => fireEvent.keyDown(window, { key });
it("triages a selection, supports keys and refreshes external edits", async () => {
  const { user, post, state, events, fetch } = mount();
  await screen.findByText("Next");
  key("j");
  expect(screen.getByRole("heading", { name: "Next" })).toBeVisible();
  key("k");
  key(" ");
  expect(screen.getByLabelText("Select TASK-1")).toBeChecked();
  key(" ");
  key("Escape");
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
  await waitFor(() => expect(button(/Undo/)).toBeEnabled());
  key("u");
  await waitFor(() => expect(post).toHaveBeenLastCalledWith("/api/undo", {}));
  await user.click(button(/Undo/));
  await user.click(button(/Next/));
  await user.click(button("Bugs"));
  expect(screen.getByRole("searchbox")).toHaveValue("type:bug");
  key("/");
  const search = screen.getByRole("searchbox");
  expect(search).toHaveFocus();
  await user.clear(search);
  await user.type(search, "auth");
  await waitFor(() =>
    expect(
      fetch.mock.calls.some(([path]) =>
        path.includes("is%3Aopen%2Cclosed+auth"),
      ),
    ).toBe(true),
  );
  state.tasks = [];
  events.dispatchEvent(new Event("change"));
  await screen.findByText("No matching tasks");
  await user.click(button(/^Inbox/));
  await screen.findByText("Inbox is clear");
  key("2");
  key("k");
  key(" ");
  key("q");
  state.fail = true;
  key("u");
  key("u");
  await screen.findByRole("alert");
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
  await user.click(dialog.getByText("Create task"));
  await waitFor(() =>
    expect(post).toHaveBeenCalledWith(
      "/api/create",
      expect.objectContaining({ title: "New title", labels: [] }),
    ),
  );
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  await user.click(button("Edit"));
  state.fail = true;
  await user.click(button("Save changes"));
  await screen.findByText("stale edit");
  state.fail = false;
  await user.click(button("Save changes"));
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  await user.click(button("Edit"));
  await user.click(button("Cancel"));
  const ready = async () => waitFor(() => expect(button(/Undo/)).toBeEnabled());
  await user.click(within(screen.getByRole("article")).getByRole("checkbox"));
  await ready();
  expect(post).toHaveBeenLastCalledWith(
    "/api/edit",
    expect.objectContaining({ checklist: { index: 0, checked: true } }),
  );
  await user.selectOptions(screen.getByLabelText("Priority"), "low");
  await ready();
  await user.selectOptions(screen.getByLabelText("Set status"), "todo");
  await ready();
  // Only the task's own labels show until the list is opened.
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
  await user.type(screen.getByLabelText("Note"), "note");
  await user.click(button("Append note"));
  await ready();
  expect(post).toHaveBeenLastCalledWith(
    "/api/edit",
    expect.objectContaining({ note: "note" }),
  );
});
it("shows PRs with an empty task tree and refreshes only on request", async () => {
  const { state, user, post } = mount();
  state.tasks = [];
  await user.click(button(/Pull Requests/));
  await screen.findByRole("heading", { name: "Release" });
  expect(screen.getByRole("link")).toHaveAttribute("href", pr.url);
  expect(post).not.toHaveBeenCalled();
  await user.click(button(/Release/));
  await user.click(
    within(screen.getByRole("navigation")).getByRole("button", {
      name: /org\/app/,
    }),
  );
  state.prs = [];
  await user.click(button(/Refresh from GitHub/));
  await screen.findByText(/No pull requests cached/);
  expect(post).toHaveBeenCalledWith("/api/sync", { repo: "org/app" });
});
it("accepts and dismisses from the selection bar, the detail pane and keys", async () => {
  const { user, post } = mount();
  await screen.findByText("Next");
  const ready = async () => waitFor(() => expect(button(/Undo/)).toBeEnabled());
  const last = (ids: string[], status: string) =>
    waitFor(() =>
      expect(post).toHaveBeenLastCalledWith(
        "/api/edit",
        expect.objectContaining({ ids, status }),
      ),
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
  await user.click(button(/Search/));
  expect(screen.getByRole("searchbox")).toHaveFocus();
});
it("shows plain-text server errors as they are", async () => {
  const { state } = mount();
  await screen.findByText("Next");
  state.fail = "text";
  key("a");
  expect(await screen.findByRole("alert")).toHaveTextContent("forbidden origin");
  state.fail = "empty";
  await waitFor(() => expect(button(/Undo/)).toBeEnabled());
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
  await screen.findByRole("heading", { name: "Example" });
  await user.click(button(/^Tasks/));
  // Group bands are the buttons that fold; rows also name their status.
  const band = (name: RegExp) =>
    screen
      .getAllByRole("button", { name })
      .find((b) => b.hasAttribute("aria-expanded"))!;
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
  await waitFor(() => expect(button(/Undo/)).toBeEnabled());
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
  // A search that finds only closed tasks shows them unfolded.
  state.tasks = [{ ...another, status: "dismissed" }];
  await user.type(screen.getByRole("searchbox"), "status:dismissed");
  await screen.findByRole("heading", { name: /Dismissed/ });
  expect(
    screen.queryAllByRole("button", { expanded: false, name: /Dismissed/ }),
  ).toHaveLength(0);
});
it("keeps the repository list in place when one is picked", async () => {
  const { user, state, events } = mount();
  await screen.findByText("Next");
  state.tasks = [
    { ...task, repo: "org/web" },
    { ...another, repo: "org/api" },
    { ...another, id: "TASK-3", repo: "org/web", status: "todo" },
  ];
  state.prs = [{ ...pr, repo: "org/cli" }, { ...merged, repo: "org/api" }];
  events.dispatchEvent(new Event("change"));
  const nav = within(await screen.findByRole("navigation"));
  const repos = () =>
    nav.getAllByRole("button", { name: /^(All repositories|org\/)/ });
  const names = () => repos().map((b) => b.textContent);
  const colors = () =>
    repos().map((b) => (b.firstChild as HTMLElement).style.background);
  // Every page lists the same repositories, those of tasks and PRs alike,
  // and counts only what it shows; a repository with none shows no count.
  await waitFor(() =>
    expect(names()).toEqual([
      "All repositories2",
      "org/app",
      "org/api1",
      "org/cli",
      "org/web1",
    ]),
  );
  const inboxColors = colors();
  await user.click(button(/^Tasks/));
  expect(names()).toEqual([
    "All repositories3",
    "org/app",
    "org/api1",
    "org/cli",
    "org/web2",
  ]);
  await user.click(button(/Pull Requests/));
  expect(names()).toEqual([
    "All repositories1",
    "org/app",
    "org/api",
    "org/cli1",
    "org/web",
  ]);
  expect(colors()).toEqual(inboxColors);
  await user.click(nav.getByRole("button", { name: /org\/web/ }));
  expect(names().map((n) => n!.replace(/\d+$/, ""))).toEqual([
    "All repositories",
    "org/app",
    "org/api",
    "org/cli",
    "org/web",
  ]);
  expect(colors()).toEqual(inboxColors);
});
it("orders PR groups and folds merged and closed ones", async () => {
  const { user, state, events } = mount();
  await screen.findByText("Next");
  const at = (n: number, group: string) => ({
    ...pr,
    number: n,
    title: "PR " + n,
    url: pr.url.replace(/1$/, String(n)),
    group,
  });
  state.prs = [
    at(5, "merged"),
    { ...at(6, "queued"), ci: "none" },
    at(7, "closed"),
    at(8, "draft"),
    at(9, "ready_to_merge"),
  ];
  events.dispatchEvent(new Event("change"));
  await user.click(button(/Pull Requests/));
  const bands = () =>
    screen.getAllByRole("heading", { level: 3 }).map((h) => h.textContent);
  await waitFor(() =>
    expect(bands()).toEqual([
      "Ready to merge1",
      "Draft1",
      "Merged1",
      "Closed1",
      "Queued1",
    ]),
  );
  // Only open PRs are counted, and the first open one is shown.
  expect(screen.getByRole("heading", { level: 1 }).nextSibling).toHaveTextContent("3");
  expect(screen.getByRole("heading", { level: 2, name: "PR 9" })).toBeVisible();
  expect(screen.queryByText("PR 5")).toBeNull();
  const merged = screen
    .getAllByRole("button", { name: /Merged/ })
    .find((b) => b.hasAttribute("aria-expanded"))!;
  await user.click(merged);
  await user.click(button(/PR 5/));
  expect(screen.getByRole("heading", { level: 2, name: "PR 5" })).toBeVisible();
  await user.click(merged);
  expect(screen.queryByRole("button", { name: /PR 5/ })).toBeNull();
  // With only finished PRs there is nothing to fold them under.
  state.prs = [at(5, "merged")];
  events.dispatchEvent(new Event("change"));
  await screen.findByRole("button", { name: /PR 5/ });
});
