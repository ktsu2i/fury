import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import type { Task } from "../lib/api";
import { fakeApi, task } from "../test/fakes";
import { renderApp } from "../test/render";

const iso = new Date().toISOString();
const run = { id: 5, task_id: "", agent: "claude", branch: "b", state: "running", lease_expires_at: iso, started_at: iso };

const list = () => screen.getByRole("list", { name: "Tasks" });
const rowOf = (id: string) => within(list()).getByText(id).closest("[role=listitem]")!;
const detail = (id: string) => screen.findByRole("complementary", { name: `${id} details` });

async function open(url: string, tasks: Task[], overrides = {}) {
  const api = fakeApi({ tasks }, overrides);
  const view = renderApp(url);
  if (tasks.length) await screen.findByRole("list", { name: "Tasks" });
  else await screen.findByText("No tasks");
  return { ...view, api };
}

const board = [
  task(1, { status: "todo" }),
  task(2, { status: "in-progress", run }),
  task(3, { status: "in-progress", stalled: true, run }),
  task(4, { status: "in-review", pull_requests: [{ number: 9, title: "", url: "", state: "open", group: "needs_my_review" }] }),
  task(5, { status: "done", updated_at: "2026-01-01T00:00:00Z" }),
  task(6, { status: "done", updated_at: "2026-02-01T00:00:00Z" }),
  task(7, { status: "dismissed" }),
];

describe("Tasks", () => {
  it("groups open tasks by status with stalled ones first, and counts closed ones", async () => {
    await open("/tasks", board);
    await within(list()).findByText("TASK-1");
    expect(list()).toHaveTextContent(/Todo1.*In Progress2.*In Review1.*Done ▸2.*Dismissed ▸1/);
    const ids = within(list())
      .getAllByRole("listitem")
      .map((r) => r.textContent!.match(/TASK-\d/)![0]);
    expect(ids).toEqual(["TASK-1", "TASK-3", "TASK-2", "TASK-4"]);
    expect(rowOf("TASK-3")).toHaveTextContent("Stalled");
    expect(rowOf("TASK-2")).toHaveTextContent("claude · running");
    expect(rowOf("TASK-4")).toHaveTextContent("Needs my review");
    expect(rowOf("TASK-1")).not.toHaveTextContent("running");
  });

  it("shows row notes only when they apply", async () => {
    await open("/tasks", [
      task(1, { status: "in-progress" }),
      task(2, { status: "in-progress", run: { ...run, state: "finished" } }),
      task(3, { status: "in-review" }),
      task(4, { status: "in-review", pull_requests: [{ number: 1, title: "", url: "", state: "merged", group: "merged" }] }),
      task(5, { status: "in-review", pull_requests: [{ number: 2, title: "", url: "", state: "open" }] }),
      task(6, { status: "in-review", pull_requests: [{ number: 3, title: "", url: "", state: "open", group: "bogus" }] }),
    ]);
    await within(list()).findByText("TASK-1");
    for (const id of ["TASK-1", "TASK-2", "TASK-3", "TASK-4", "TASK-5", "TASK-6"]) expect(rowOf(id).querySelector(".rounded-full.border")).toBeNull();
  });

  it("opens and closes the finished groups", async () => {
    const { router, user } = await open("/tasks", board);
    await user.click(screen.getByRole("button", { name: "Show Done" }));
    await waitFor(() => expect(router.state.location.search.closed).toBe("done"));
    expect(await within(list()).findByText("TASK-6")).toBeInTheDocument();
    // Most recently updated first.
    expect(list().textContent!.indexOf("TASK-6")).toBeLessThan(list().textContent!.indexOf("TASK-5"));
    await user.click(screen.getByRole("button", { name: /^Dismissed ▸/ }));
    await waitFor(() => expect(router.state.location.search.closed).toBe("both"));
    await user.click(screen.getByRole("button", { name: "Hide Done" }));
    await waitFor(() => expect(router.state.location.search.closed).toBe("dismissed"));
    await user.click(screen.getByRole("button", { name: "Hide Dismissed" }));
    await waitFor(() => expect(router.state.location.search.closed).toBeUndefined());
    await user.click(screen.getByRole("button", { name: "Show Dismissed" }));
    await waitFor(() => expect(router.state.location.search.closed).toBe("dismissed"));
    await user.click(screen.getByRole("button", { name: /^Done ▸/ }));
    await waitFor(() => expect(router.state.location.search.closed).toBe("both"));
    await user.click(screen.getByRole("button", { name: /^Done2/ }));
    await waitFor(() => expect(router.state.location.search.closed).toBe("dismissed"));
  });

  it("validates its search", async () => {
    for (const closed of ["done", "dismissed", "both"]) {
      const view = await open(`/tasks?closed=${closed}&repo=&sel=`, board);
      expect(view.router.state.location.search).toEqual({ closed });
      view.unmount();
    }
    const { router } = await open("/tasks?closed=all", board);
    expect(router.state.location.search).toEqual({});
  });

  it("says Loading, No tasks, or the error", async () => {
    let release!: () => void;
    const gate = new Promise<void>((r) => (release = r));
    fakeApi({}, { "GET /api/tasks": async () => (await gate, []) });
    const view = renderApp("/tasks");
    expect(await screen.findByText("Loading…")).toBeInTheDocument();
    release();
    expect(await screen.findByText("No tasks")).toBeInTheDocument();
    expect(screen.getAllByRole("complementary").at(-1)).toBeEmptyDOMElement();
    view.unmount();
    fakeApi({}, { "GET /api/tasks": () => Response.json({ error: "db locked" }, { status: 500 }) });
    renderApp("/tasks");
    expect(await screen.findByText("db locked")).toBeInTheDocument();
  });

  it("moves with j/k and the arrows, and by clicking", async () => {
    const { router, user } = await open("/tasks", board);
    await detail("TASK-1");
    await user.keyboard("j");
    await waitFor(() => expect(router.state.location.search.sel).toBe("TASK-3"));
    await user.keyboard("{ArrowDown}");
    await waitFor(() => expect(router.state.location.search.sel).toBe("TASK-2"));
    await user.keyboard("k");
    await waitFor(() => expect(router.state.location.search.sel).toBe("TASK-3"));
    await user.keyboard("{ArrowUp}");
    await waitFor(() => expect(router.state.location.search.sel).toBe("TASK-1"));
    await user.click(within(list()).getByText("Task 4"));
    expect(await detail("TASK-4")).toBeInTheDocument();
  });

  it("explains a stalled task", async () => {
    const lease = new Date(2026, 11, 18, 9, 30).toISOString();
    const { user } = await open("/tasks", [
      task(4, { status: "todo" }),
      task(1, { status: "in-progress", stalled: true, run: { ...run, lease_expires_at: lease } }),
      task(2, { status: "in-progress", stalled: true, run: { ...run, state: "finished" } }),
      task(3, { status: "in-progress", stalled: true }),
    ]);
    expect(await detail("TASK-4")).not.toHaveTextContent("The Run");
    await user.keyboard("j");
    expect(await detail("TASK-1")).toHaveTextContent("The Run's lease (until 12/18 09:30) has expired");
    await user.keyboard("j");
    expect(await detail("TASK-2")).toHaveTextContent("The Run finished but no pull request was found.");
    await user.keyboard("j");
    expect(await detail("TASK-3")).toHaveTextContent("The Run finished but no pull request was found.");
  });

  it("requeues tasks that can go back to Todo", async () => {
    const cases: [Task, boolean][] = [
      [task(1, { status: "in-progress", stalled: true }), true],
      [task(1, { status: "dismissed" }), true],
      [task(1, { status: "in-review" }), true],
      [task(1, { status: "in-review", pull_requests: [{ number: 1, title: "", url: "", state: "closed" }] }), true],
      [task(1, { status: "in-review", pull_requests: [{ number: 1, title: "", url: "", state: "open" }] }), false],
      [task(1, { status: "todo" }), false],
    ];
    for (const [t, can] of cases) {
      const { api, user, unmount } = await open("/tasks?closed=both", [t]);
      const aside = await detail("TASK-1");
      expect(within(aside).queryByRole("button", { name: /Back to Todo/ }) !== null).toBe(can);
      await user.keyboard("r");
      if (can) await waitFor(() => expect(api.called("POST /api/tasks/requeue")[0]!.body).toEqual({ ids: ["TASK-1"] }));
      else expect(api.called("POST /api/tasks/requeue")).toHaveLength(0);
      if (can) {
        await user.click(within(aside).getByRole("button", { name: /Back to Todo/ }));
        await waitFor(() => expect(api.called("POST /api/tasks/requeue")).toHaveLength(2));
        expect(await screen.findAllByText("Moved TASK-1 back to Todo")).not.toHaveLength(0);
      }
      unmount();
    }
  });

  it("dismisses todo tasks only", async () => {
    const { api, user, unmount } = await open("/tasks", [task(1, { status: "in-progress" })]);
    await detail("TASK-1");
    await user.keyboard("x");
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    unmount();

    const second = await open("/tasks", [task(1, { status: "todo" })]);
    await detail("TASK-1");
    await second.user.keyboard("x");
    const dialog = await screen.findByRole("dialog", { name: "Dismiss task" });
    fireEvent.keyDown(window, { key: "j" });
    await second.user.type(within(dialog).getByLabelText("Reason (optional)"), "stale{Enter}");
    await waitFor(() => expect(second.api.called("POST /api/tasks/dismiss")[0]!.body).toEqual({ ids: ["TASK-1"], note: "stale" }));
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    await second.user.click(screen.getByRole("button", { name: /^Dismiss/ }));
    await second.user.click(await screen.findByRole("button", { name: /Cancel/ }));
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    expect(api.called("POST /api/tasks/dismiss")).toHaveLength(0);
  });

  it("does nothing with no tasks", async () => {
    const { api, user } = await open("/tasks", []);
    await user.keyboard("jkrxpl");
    expect(api.called("POST /api/tasks/requeue")).toHaveLength(0);
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(screen.queryByRole("menu")).not.toBeInTheDocument();
  });

  it("sets priority and labels, and undoes", async () => {
    const { api, user } = await open("/tasks?repo=acme/blog", [task(1, { status: "todo", labels: ["type:bug"] })]);
    await detail("TASK-1");
    await user.keyboard("p");
    await user.keyboard("3");
    await waitFor(() => expect(api.called("PATCH /api/tasks/TASK-1")[0]!.body).toEqual({ priority: "low" }));
    await waitFor(() => expect(screen.queryByRole("menu")).not.toBeInTheDocument());
    await user.click(screen.getByRole("button", { name: /^Priority/ }));
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("menu")).not.toBeInTheDocument());

    await user.keyboard("l");
    await user.click(await screen.findByRole("menuitemcheckbox", { name: /bug/ }));
    await waitFor(() => expect(api.called("PATCH /api/tasks/TASK-1")[1]!.body).toEqual({ remove_labels: ["type:bug"] }));
    await user.click(screen.getByRole("menuitemcheckbox", { name: /docs/ }));
    await waitFor(() => expect(api.called("PATCH /api/tasks/TASK-1")[2]!.body).toEqual({ add_labels: ["type:docs"] }));
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("menu")).not.toBeInTheDocument());
    await user.click(screen.getByRole("button", { name: /^Labels/ }));
    expect(await screen.findByRole("menu", { name: "Labels" })).toBeInTheDocument();
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("menu")).not.toBeInTheDocument());

    await user.keyboard("{Control>}z{/Control}");
    await waitFor(() => expect(api.called("POST /api/undo")).toHaveLength(1));
  });

  it("falls back to default levels and no labels without a config", async () => {
    const { user } = await open("/tasks", [task(1, { status: "todo" })], { "GET /api/config": () => new Promise(() => {}) });
    await detail("TASK-1");
    await user.keyboard("l");
    expect(await screen.findByText("No labels defined in fury.yaml")).toBeInTheDocument();
  });
});
