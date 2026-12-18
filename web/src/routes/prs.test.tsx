import { screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import type { PullRequest } from "../lib/api";
import { fakeApi, pr, task } from "../test/fakes";
import { renderApp } from "../test/render";

const list = () => screen.getByRole("list", { name: "Pull Requests" });
const detail = (n: number) => screen.findByRole("complementary", { name: `#${n} details` });

async function open(url: string, prs: PullRequest[], overrides = {}) {
  const api = fakeApi({ prs, tasks: [task(42, { title: "Linked task" })] }, overrides);
  const view = renderApp(url);
  if (prs.length) await screen.findByRole("list", { name: "Pull Requests" });
  else await screen.findByText(/No open pull requests/);
  return { ...view, api };
}

const prs = [
  pr(1, { group: "draft" }),
  pr(2, { group: "needs_fixes", ci_state: "failure", review_decision: "changes_requested", mergeable: "conflicting" }),
  pr(3, { group: "ready_to_merge", tasks: ["TASK-42", "TASK-43"] }),
  pr(4, { group: "merged" }),
  pr(5, { group: "waiting_for_ci", ci_state: "pending" }),
];

describe("Pull Requests", () => {
  it("lists open PRs by group", async () => {
    await open("/prs", prs);
    expect(list()).toHaveTextContent(/Ready to merge1.*Needs fixes · CI failed, changes requested or conflicts1.*Waiting for CI1.*Draft1/);
    expect(list()).not.toHaveTextContent("Needs my review");
    expect(list()).not.toHaveTextContent("#4");
    expect(within(list()).getAllByRole("listitem")[0]).toHaveTextContent("#3PR 3TASK-42, TASK-43blog");
    expect(screen.getByRole("heading", { name: "Pull Requests" }).nextElementSibling).toHaveTextContent("5");
  });

  it("says Loading, then how to sync, or the error", async () => {
    let release!: () => void;
    const gate = new Promise<void>((r) => (release = r));
    fakeApi({}, { "GET /api/prs": async () => (await gate, []) });
    const view = renderApp("/prs");
    expect(await screen.findByText("Loading…")).toBeInTheDocument();
    release();
    expect(await screen.findByText("No open pull requests. Press R to sync.")).toBeInTheDocument();
    expect(screen.getAllByRole("complementary").at(-1)).toBeEmptyDOMElement();
    view.unmount();
    fakeApi({}, { "GET /api/prs": () => Response.json({ error: "no token" }, { status: 500 }) });
    renderApp("/prs");
    expect(await screen.findByText("no token")).toBeInTheDocument();
  });

  it("validates its search", async () => {
    const { router } = await open("/prs?repo=&sel=", prs);
    expect(router.state.location.search).toEqual({});
  });

  it("moves with j/k and the arrows, and by clicking", async () => {
    const { router, user } = await open("/prs", prs);
    await detail(3);
    await user.keyboard("k");
    await waitFor(() => expect(router.state.location.search.sel).toBe("acme/blog#3"));
    await user.keyboard("j");
    await waitFor(() => expect(router.state.location.search.sel).toBe("acme/blog#2"));
    await user.keyboard("{ArrowDown}{ArrowDown}");
    await waitFor(() => expect(router.state.location.search.sel).toBe("acme/blog#1"));
    await user.keyboard("j");
    await user.keyboard("{ArrowUp}");
    await waitFor(() => expect(router.state.location.search.sel).toBe("acme/blog#5"));
    await user.click(within(list()).getByText("PR 2"));
    await detail(2);
    expect(within(list()).getByText("PR 2").parentElement).toHaveAttribute("aria-current", "true");
  });

  it("shows a linked PR in full and opens its task", async () => {
    const opened = vi.spyOn(window, "open").mockReturnValue(null);
    const { router, user } = await open("/prs?repo=acme/blog", prs);
    const aside = await detail(3);
    expect(aside).toHaveTextContent("Ready to merge");
    expect(aside).toHaveTextContent("fix-3 · octo");
    expect(await within(aside).findByText("Linked task", { exact: false })).toBeInTheDocument();
    expect(aside).toHaveTextContent("TASK-42, TASK-43");
    expect(aside).toHaveTextContent("CIPassed");
    expect(aside).toHaveTextContent("ReviewNo review required");
    expect(aside).toHaveTextContent("MergeableMergeable");
    expect(aside).toHaveTextContent("+10 −2");
    expect(within(aside).getByRole("link", { name: /Open on GitHub/ })).toHaveAttribute("href", "https://github.com/acme/blog/pull/3");
    await user.keyboard("o");
    expect(opened).toHaveBeenCalledWith("https://github.com/acme/blog/pull/3", "_blank", "noopener");
    await user.keyboard("t");
    await waitFor(() => expect(router.state.location.pathname).toBe("/tasks"));
    expect(router.state.location.search).toEqual({ repo: "acme/blog", sel: "TASK-42" });
    opened.mockRestore();
  });

  it("opens the task from the button", async () => {
    const { router, user } = await open("/prs", prs);
    const aside = await detail(3);
    await user.click(within(aside).getByRole("button", { name: /Open task/ }));
    await waitFor(() => expect(router.state.location.search).toEqual({ sel: "TASK-42" }));
  });

  it("explains why a PR needs fixes", async () => {
    const { router, user } = await open("/prs?sel=acme/blog%232", prs);
    const aside = await detail(2);
    expect(aside).toHaveTextContent("CI is failing. A review requested changes. It conflicts with the base branch.");
    expect(aside).toHaveTextContent("CIFailed");
    expect(aside).toHaveTextContent("ReviewChanges requested");
    expect(aside).toHaveTextContent("MergeableConflicts");
    expect(aside).toHaveTextContent("Not linked (link it with fury pr link)");
    expect(within(aside).getByRole("button", { name: /Open task/ })).toBeDisabled();
    await user.keyboard("t");
    expect(router.state.location.pathname).toBe("/prs");
  });

  it("describes every CI, review and mergeable state", async () => {
    const show = async (o: Partial<PullRequest>) => {
      const view = await open("/prs", [pr(1, { author: "", group: "needs_fixes", ...o })]);
      const aside = await detail(1);
      const text = aside.textContent!;
      view.unmount();
      return text;
    };
    let t = await show({ ci_state: "pending", review_decision: "approved", mergeable: "unknown" });
    expect(t).toContain("CIRunning");
    expect(t).toContain("ReviewApproved");
    expect(t).toContain("MergeableChecking");
    expect(t).toContain("fix-1Task");
    expect(t).not.toContain("CI is failing");
    t = await show({ ci_state: "none", review_decision: "review_required", mergeable: "blocked" });
    expect(t).toContain("CINone");
    expect(t).toContain("ReviewNot reviewed");
    expect(t).toContain("Mergeableblocked");
    t = await show({ ci_state: "skipped" });
    expect(t).toContain("CIskipped");
  });

  it("does nothing with no PRs", async () => {
    const opened = vi.spyOn(window, "open").mockReturnValue(null);
    const { router, user } = await open("/prs", []);
    await user.keyboard("jkot{ArrowDown}{ArrowUp}");
    expect(opened).not.toHaveBeenCalled();
    expect(router.state.location.pathname).toBe("/prs");
    opened.mockRestore();
  });

  it("syncs from the button and with r", async () => {
    let release!: () => void;
    let gate = new Promise<void>((r) => (release = r));
    const results = [{ repository: "acme/blog", prs: 2, linked: [], transitions: [] }, { repository: "acme/api", prs: 1, linked: [], transitions: [] }];
    const { api, user } = await open("/prs?repo=acme/blog", prs, { "POST /api/prs/sync": async () => (await gate, results) });
    await user.click(screen.getByRole("button", { name: /^Sync/ }));
    const busy = await screen.findByRole("button", { name: /Syncing…/ });
    expect(busy).toBeDisabled();
    expect(busy.querySelector("svg")).toHaveClass("animate-spin");
    // r is ignored while a sync runs.
    await user.keyboard("r");
    release();
    expect(await screen.findByText("Synced 3 pull request(s)")).toBeInTheDocument();
    expect(api.called("POST /api/prs/sync")).toHaveLength(1);
    expect(api.called("POST /api/prs/sync")[0]!.body).toEqual({ repo: "acme/blog" });
    await waitFor(() => expect(screen.getByRole("button", { name: /^Sync/ }).querySelector("svg")).not.toHaveClass("animate-spin"));

    gate = Promise.resolve();
    await user.keyboard("r");
    await waitFor(() => expect(api.called("POST /api/prs/sync")).toHaveLength(2));
  });

  it("shows a sync failure", async () => {
    const { user } = await open("/prs", prs, { "POST /api/prs/sync": () => Response.json({ error: "rate limited" }, { status: 429 }) });
    await user.keyboard("r");
    expect(await screen.findByText("rate limited")).toBeInTheDocument();
  });
});
