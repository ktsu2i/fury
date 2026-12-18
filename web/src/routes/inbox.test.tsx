import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { fakeApi, task } from "../test/fakes";
import { renderApp } from "../test/render";

const daysAgo = (d: number) => {
  const t = new Date();
  t.setHours(12, 0, 0, 0);
  t.setDate(t.getDate() - d);
  return t.toISOString();
};

const list = () => screen.getByRole("list", { name: "Tasks" });
const focusedRow = () => within(list()).getAllByRole("listitem").find((r) => r.firstElementChild!.getAttribute("aria-current") === "true");
const detail = (id: string) => screen.findByRole("complementary", { name: `${id} details` });

async function open(url: string, tasks = [task(1), task(2), task(3)], overrides = {}) {
  const api = fakeApi({ tasks }, overrides);
  const view = renderApp(url);
  if (tasks.length) await screen.findByRole("list", { name: "Tasks" });
  else await screen.findByText("Inbox zero");
  return { ...view, api };
}

describe("Inbox", () => {
  it("groups tasks by when they were filed", async () => {
    await open("/inbox", [task(1, { created_at: daysAgo(0) }), task(2, { created_at: daysAgo(1) }), task(3, { created_at: daysAgo(3) }), task(4, { created_at: daysAgo(30) })]);
    expect(list()).toHaveTextContent(/Today1.*Yesterday1.*This week1.*Older1/);
    expect(screen.getByRole("heading", { name: "Inbox" }).nextElementSibling).toHaveTextContent("4");
  });

  it("says Loading, then Inbox zero", async () => {
    let release!: () => void;
    const gate = new Promise<void>((r) => (release = r));
    fakeApi({}, { "GET /api/tasks": async () => (await gate, []) });
    renderApp("/inbox");
    expect(await screen.findByText("Loading…")).toBeInTheDocument();
    release();
    expect(await screen.findByText("Inbox zero")).toBeInTheDocument();
    expect(screen.getByRole("complementary")).toBeEmptyDOMElement();
  });

  it("shows a load error", async () => {
    fakeApi({}, { "GET /api/tasks": () => Response.json({ error: "bad query" }, { status: 400 }) });
    renderApp("/inbox?q=nope:x");
    expect(await screen.findByText("bad query")).toBeInTheDocument();
  });

  it("validates its search", async () => {
    const { router } = await open("/inbox?repo=&q=&sel=&sort=");
    expect(router.state.location.search).toEqual({});
  });

  it("moves focus with j/k and the arrows, and by clicking", async () => {
    const { router, user } = await open("/inbox");
    expect(await detail("TASK-1")).toBeInTheDocument();
    await user.keyboard("j");
    await waitFor(() => expect(router.state.location.search.sel).toBe("TASK-2"));
    await user.keyboard("{ArrowDown}");
    await waitFor(() => expect(router.state.location.search.sel).toBe("TASK-3"));
    await user.keyboard("k");
    await waitFor(() => expect(router.state.location.search.sel).toBe("TASK-2"));
    await user.keyboard("{ArrowUp}");
    await waitFor(() => expect(router.state.location.search.sel).toBe("TASK-1"));
    await user.click(screen.getByText("Task 3"));
    await waitFor(() => expect(focusedRow()).toHaveTextContent("TASK-3"));
    expect(await detail("TASK-3")).toBeInTheDocument();
  });

  it("marks a focused unseen task seen after a moment", async () => {
    const { api } = await open("/inbox", [task(1, { unseen: true }), task(2)]);
    await waitFor(() => expect(api.called("POST /api/tasks/seen")).toHaveLength(1), { timeout: 2000 });
    expect(api.called("POST /api/tasks/seen")[0]!.body).toEqual({ ids: ["TASK-1"], seen: true });
  });

  it("approves the focused task and moves on", async () => {
    const { api, router, user } = await open("/inbox?sel=TASK-2");
    await detail("TASK-2");
    await user.keyboard("a");
    await waitFor(() => expect(api.called("POST /api/tasks/approve")[0]!.body).toEqual({ ids: ["TASK-2"] }));
    expect(router.state.location.search.sel).toBe("TASK-3");
    expect(await screen.findByText("Approved TASK-2")).toBeInTheDocument();
  });

  it("keeps focus when the query does not drop triaged tasks", async () => {
    const { api, router, user } = await open("/inbox?q=type:bug&sel=TASK-2");
    await detail("TASK-2");
    await user.click(screen.getByRole("button", { name: /^Approve/ }));
    await waitFor(() => expect(api.called("POST /api/tasks/approve")).toHaveLength(1));
    expect(router.state.location.search.sel).toBe("TASK-2");
    await user.keyboard("x");
    await user.type(await screen.findByLabelText("Reason (optional)"), "{Enter}");
    await waitFor(() => expect(api.called("POST /api/tasks/dismiss")).toHaveLength(1));
    expect(router.state.location.search.sel).toBe("TASK-2");
  });

  it("does nothing on an empty list", async () => {
    const { api, user } = await open("/inbox", []);
    await user.keyboard("ajkx p l {Escape}");
    expect(api.called("POST /api/tasks/approve")).toHaveLength(0);
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(screen.queryByRole("menu")).not.toBeInTheDocument();
  });

  it("dismisses with a reason", async () => {
    const { api, router, user } = await open("/inbox?sel=TASK-3");
    await detail("TASK-3");
    await user.keyboard("x");
    const dialog = await screen.findByRole("dialog", { name: "Dismiss task" });
    // Shortcuts are off while the dialog is open.
    fireEvent.keyDown(window, { key: "j" });
    await user.type(within(dialog).getByLabelText("Reason (optional)"), "duplicate{Enter}");
    await waitFor(() => expect(api.called("POST /api/tasks/dismiss")[0]!.body).toEqual({ ids: ["TASK-3"], note: "duplicate" }));
    expect(router.state.location.search.sel).toBe("TASK-2");
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
  });

  it("closes the dismiss dialog on cancel", async () => {
    const { api, user } = await open("/inbox");
    await detail("TASK-1");
    await user.click(screen.getByRole("button", { name: /^Dismiss/ }));
    await user.click(await screen.findByRole("button", { name: /Cancel/ }));
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    expect(api.called("POST /api/tasks/dismiss")).toHaveLength(0);
  });

  it("acts on checked rows in bulk", async () => {
    const { api, user } = await open("/inbox");
    await detail("TASK-1");
    await user.keyboard(" ");
    await user.click(screen.getByRole("checkbox", { name: "Select TASK-3" }));
    expect(await screen.findByText("2 selected")).toBeInTheDocument();
    await user.keyboard("{Escape}");
    expect(screen.queryByText("2 selected")).not.toBeInTheDocument();

    await user.click(screen.getByRole("checkbox", { name: "Select TASK-2" }));
    await user.click(screen.getByRole("checkbox", { name: "Select TASK-3" }));
    await user.click(screen.getByRole("button", { name: "Clear Esc" }));
    expect(screen.queryByText("selected", { exact: false })).not.toBeInTheDocument();

    await user.click(screen.getByRole("checkbox", { name: "Select TASK-1" }));
    await user.click(screen.getByRole("checkbox", { name: "Select TASK-2" }));
    const bar = screen.getByText("2 selected").parentElement!;
    await user.click(within(bar).getByRole("button", { name: /Dismiss/ }));
    expect(await screen.findByRole("dialog", { name: "Dismiss 2 tasks" })).toBeInTheDocument();
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());

    await user.click(within(bar).getByRole("button", { name: /Approve/ }));
    await waitFor(() => expect(api.called("POST /api/tasks/approve")[0]!.body).toEqual({ ids: ["TASK-1", "TASK-2"] }));
    expect(await screen.findByText("Approved 2 tasks")).toBeInTheDocument();
  });

  it("undoes with mod+z", async () => {
    const { api, user } = await open("/inbox");
    await user.keyboard("{Meta>}z{/Meta}");
    await waitFor(() => expect(api.called("POST /api/undo")).toHaveLength(1));
  });

  it("syncs with r, ignoring failures", async () => {
    const { api, user } = await open("/inbox?repo=acme/blog", [task(1)], { "POST /api/prs/sync": () => Response.json({ error: "offline" }, { status: 502 }) });
    await user.keyboard("r");
    await waitFor(() => expect(api.called("POST /api/prs/sync")[0]!.body).toEqual({ repo: "acme/blog" }));
    expect(screen.queryByText("offline")).not.toBeInTheDocument();
  });

  it("cycles the sort", async () => {
    const { router, user } = await open("/inbox");
    const sort = screen.getByRole("button", { name: "Sort: Newest" });
    await user.click(sort);
    await waitFor(() => expect(router.state.location.search.sort).toBe("priority"));
    expect(list()).toHaveTextContent("By priority");
    await user.click(screen.getByRole("button", { name: "Sort: Priority" }));
    await waitFor(() => expect(router.state.location.search.sort).toBe("updated"));
    expect(list()).toHaveTextContent("By update");
    await user.click(screen.getByRole("button", { name: "Sort: Updated" }));
    await waitFor(() => expect(router.state.location.search.sort).toBeUndefined());
  });

  it("treats an unknown sort as Newest", async () => {
    await open("/inbox?sort=bogus");
    expect(screen.getByRole("button", { name: "Sort: Newest" })).toBeInTheDocument();
    expect(list()).toHaveTextContent("By update");
  });

  it("applies a query, and the default one without q", async () => {
    const { api, router, user } = await open("/inbox?sel=TASK-2");
    const input = screen.getByLabelText("Query");
    await user.clear(input);
    await user.type(input, "type:bug{Enter}");
    await waitFor(() => expect(router.state.location.search).toEqual({ q: "type:bug" }));
    expect(api.calls.some((c) => c.path === "/api/tasks" && c.search.get("q") === "type:bug")).toBe(true);
    await user.clear(input);
    await user.type(input, "{Enter}");
    await waitFor(() => expect(router.state.location.search).toEqual({}));
  });

  it("offers actions that fit the focused task's status", async () => {
    const buttons = async (status: string) => {
      const view = await open(`/inbox?q=status:${status}`, [task(1, { status })]);
      const aside = await detail("TASK-1");
      const names = within(aside)
        .getAllByRole("button")
        .map((b) => b.textContent!.replace(/[A-Z]$/, ""));
      view.unmount();
      return names;
    };
    expect(await buttons("inbox")).toEqual(["Approve ", "Dismiss ", "Priority ", "Labels "]);
    expect(await buttons("dismissed")).toEqual(["Approve ", "Priority ", "Labels "]);
    expect(await buttons("todo")).toEqual(["Dismiss ", "Priority ", "Labels "]);
    expect(await buttons("in-progress")).toEqual(["Priority ", "Labels "]);
  });

  it("sets the priority from the menu", async () => {
    const { api, user } = await open("/inbox?repo=acme/blog");
    await detail("TASK-1");
    await waitFor(() => expect(api.called("GET /api/config").at(-1)!.search.get("repo")).toBe("acme/blog"));
    await user.keyboard("p");
    expect(await screen.findByRole("menu", { name: "Priority" })).toBeInTheDocument();
    await user.keyboard("1");
    await waitFor(() => expect(api.called("PATCH /api/tasks/TASK-1")[0]!.body).toEqual({ priority: "high" }));
    await waitFor(() => expect(screen.queryByRole("menu")).not.toBeInTheDocument());

    await user.click(screen.getByRole("button", { name: /^Priority/ }));
    expect(await screen.findByRole("menu", { name: "Priority" })).toBeInTheDocument();
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("menu")).not.toBeInTheDocument());
  });

  it("toggles labels from the menu", async () => {
    const { api, user } = await open("/inbox", [task(1, { labels: ["type:bug"] })]);
    await detail("TASK-1");
    await user.keyboard("l");
    await user.click(await screen.findByRole("menuitemcheckbox", { name: /bug/ }));
    await waitFor(() => expect(api.called("PATCH /api/tasks/TASK-1")[0]!.body).toEqual({ remove_labels: ["type:bug"] }));
    await user.click(screen.getByRole("menuitemcheckbox", { name: /docs/ }));
    await waitFor(() => expect(api.called("PATCH /api/tasks/TASK-1")[1]!.body).toEqual({ add_labels: ["type:docs"] }));
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("menu")).not.toBeInTheDocument());
    await user.click(screen.getByRole("button", { name: /^Labels/ }));
    expect(await screen.findByRole("menu", { name: "Labels" })).toBeInTheDocument();
  });

  it("falls back to default levels and no labels without a config", async () => {
    const { user } = await open("/inbox", [task(1)], { "GET /api/config": () => new Promise(() => {}) });
    await detail("TASK-1");
    await user.keyboard("l");
    expect(await screen.findByText("No labels defined in fury.yaml")).toBeInTheDocument();
    await user.keyboard("{Escape}");
    await user.keyboard("p");
    const menu = await screen.findByRole("menu", { name: "Priority" });
    expect(within(menu).getAllByRole("menuitem").map((i) => i.textContent!.replace(/(Current)?\d$/, ""))).toEqual(["high", "medium", "low"]);
  });
});
