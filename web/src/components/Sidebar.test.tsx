import { screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { fakeApi, sidebar } from "../test/fakes";
import { renderApp } from "../test/render";

const repos = [
  { id: 1, remote_url: "", owner: "acme", name: "blog", full_name: "acme/blog", inbox: 2, unseen: 1, open: 3, prs: 1 },
  { id: 2, remote_url: "", owner: "acme", name: "api", full_name: "acme/api", inbox: 0, unseen: 0, open: 0, prs: 0 },
];
const full = sidebar({ repositories: repos, inbox: 2, prs: 0, views: [{ name: "Bugs", query: "type:bug", count: 4 }, { name: "Empty", query: "is:stalled", count: 0 }] });

const nav = () => screen.getByRole("navigation", { name: "fury" });
const link = (name: RegExp) => within(nav()).getByRole("link", { name });

describe("Sidebar", () => {
  it("shows the page's host until the sidebar loads", async () => {
    fakeApi({}, { "GET /api/sidebar": () => new Promise(() => {}) });
    renderApp("/inbox");
    expect(await screen.findByRole("navigation", { name: "fury" })).toHaveTextContent("localhost:3000");
  });

  it("shows counts, views and repositories", async () => {
    fakeApi({ sidebar: full });
    renderApp("/inbox");
    await waitFor(() => expect(nav()).toHaveTextContent("127.0.0.1:4747"));
    expect(link(/^Inbox/)).toHaveTextContent(/^Inbox2$/);
    expect(link(/^Pull Requests/)).toHaveTextContent(/^Pull Requests$/);
    expect(link(/^Tasks/)).toHaveTextContent(/^Tasks$/);
    expect(link(/^Bugs/)).toHaveTextContent("Bugs4");
    expect(link(/^Empty/)).toHaveTextContent(/^Empty$/);
    expect(link(/^All/)).toHaveTextContent("All3");
    expect(link(/^blog/)).toHaveTextContent("blog3");
    expect(link(/^api/)).toHaveTextContent(/^api$/);
    expect(nav()).toHaveTextContent("Not synced with GitHub");
  });

  it("hides views when there are none", async () => {
    fakeApi();
    renderApp("/prs");
    await waitFor(() => expect(nav()).toHaveTextContent("127.0.0.1:4747"));
    expect(nav()).not.toHaveTextContent("Views");
  });

  it.each([
    ["/inbox", "Inbox", "All"],
    ["/inbox?sel=TASK-1", "Inbox", "All"],
    ["/inbox?q=type:bug", "Bugs", "All"],
    ["/inbox?repo=acme/blog&q=type:bug&sel=TASK-1", "Bugs", "blog"],
    ["/prs?sel=acme/blog%2331", "Pull Requests", "All"],
    ["/tasks?repo=acme/api&closed=done", "Tasks", "api"],
  ])("at %s marks %s and %s as current", async (url, page, repo) => {
    fakeApi({ sidebar: full });
    renderApp(url);
    await within(await screen.findByRole("navigation", { name: "fury" })).findByRole("link", { name: /^Bugs/ });
    const current = within(nav())
      .getAllByRole("link")
      .filter((l) => l.getAttribute("aria-current") === "page")
      .map((l) => l.firstElementChild!.nextElementSibling!.textContent);
    expect(current).toEqual([page, repo]);
    expect(link(new RegExp(`^${page}`))).toHaveClass("bg-active");
    expect(link(new RegExp(`^${repo}`))).toHaveClass("bg-active");
  });

  it("switches repositories, keeping the screen and its query but dropping the selection", async () => {
    fakeApi({ sidebar: full });
    const { router, user } = renderApp("/tasks?sel=TASK-1&closed=done");
    await user.click(await screen.findByRole("link", { name: /^blog/ }));
    await waitFor(() => expect(router.state.location.search).toEqual({ repo: "acme/blog", closed: "done" }));
    expect(router.state.location.pathname).toBe("/tasks");
    await user.click(link(/^All/));
    await waitFor(() => expect(router.state.location.search).toEqual({ closed: "done" }));
  });

  it.each([
    [{ syncing: true }, "Syncing with GitHub…"],
    [{ sync_error: "rate limited" }, "GitHub sync failed"],
    [{ last_synced_at: new Date().toISOString() }, "Synced with GitHub now"],
  ])("shows sync status %o", async (o, text) => {
    fakeApi({ sidebar: sidebar(o) });
    renderApp("/inbox");
    await waitFor(() => expect(nav()).toHaveTextContent(text));
  });

  it("focuses the query from the search button and the / key", async () => {
    fakeApi();
    const { user } = renderApp("/inbox");
    const query = await screen.findByLabelText("Query");
    await user.click(within(nav()).getByRole("button", { name: /Search/ }));
    expect(query).toHaveFocus();
    query.blur();
    await user.keyboard("/");
    expect(query).toHaveFocus();
  });
});
