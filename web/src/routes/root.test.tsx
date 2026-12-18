import { screen, waitFor } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { FakeEventSource, fakeApi } from "../test/fakes";
import { renderApp } from "../test/render";

describe("root", () => {
  it("redirects / to the Inbox, keeping the repository", async () => {
    fakeApi();
    const { router } = renderApp("/?repo=acme/blog");
    expect(await screen.findByRole("heading", { name: "Inbox" })).toBeInTheDocument();
    expect(router.state.location.pathname).toBe("/inbox");
    expect(router.state.location.search).toEqual({ repo: "acme/blog" });
  });

  it("drops an empty repository and listens for changes", async () => {
    fakeApi();
    const { router, user } = renderApp("/prs?repo=");
    await screen.findByRole("heading", { name: "Pull Requests" });
    expect(router.state.location.search).toEqual({});
    expect(FakeEventSource.instances[0]!.url).toBe("/api/events");
    // "/" does nothing where there is no query field.
    await user.keyboard("/");
    await waitFor(() => expect(document.activeElement).toBe(document.body));
  });
});
