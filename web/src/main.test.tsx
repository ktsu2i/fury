import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { createQueryClient } from "./app";
import { fakeApi } from "./test/fakes";

describe("main", () => {
  it("mounts the app into #root", async () => {
    fakeApi();
    document.body.innerHTML = '<div id="root"></div>';
    await import("./main");
    expect(await screen.findByRole("heading", { name: "Inbox" })).toBeInTheDocument();
  });

  it("configures queries", () => {
    expect(createQueryClient().getDefaultOptions().queries).toMatchObject({ staleTime: 5_000, retry: 1 });
  });
});
