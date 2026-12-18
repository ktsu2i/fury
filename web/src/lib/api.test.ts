import { describe, expect, it, vi } from "vitest";
import { api, ApiError, keys } from "./api";

function stubFetch(res: Response) {
  const fetch = vi.fn(async (..._: unknown[]) => res);
  vi.stubGlobal("fetch", fetch);
  return fetch;
}

describe("api", () => {
  it("GETs JSON with a query string", async () => {
    const fetch = stubFetch(Response.json([{ id: "TASK-1" }]));
    await expect(api.tasks({ repo: "acme/blog", q: "status:inbox", sort: undefined })).resolves.toEqual([{ id: "TASK-1" }]);
    expect(fetch).toHaveBeenCalledWith("/api/tasks?repo=acme%2Fblog&q=status%3Ainbox", { method: "GET", headers: undefined, body: undefined });
  });

  it("omits an empty query string", async () => {
    const fetch = stubFetch(Response.json({}));
    await api.sidebar();
    expect(fetch.mock.calls[0]![0]).toBe("/api/sidebar");
  });

  it("sends a JSON body", async () => {
    const fetch = stubFetch(Response.json([]));
    await api.dismiss(["TASK-1"]);
    expect(fetch).toHaveBeenCalledWith("/api/tasks/dismiss", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ ids: ["TASK-1"], note: "" }),
    });
  });

  it("returns undefined for 204", async () => {
    stubFetch(new Response(null, { status: 204 }));
    await expect(api.seen(["TASK-1"])).resolves.toBeUndefined();
  });

  it("throws the server's error message", async () => {
    stubFetch(Response.json({ error: "task not found" }, { status: 404, statusText: "Not Found" }));
    const err = await api.task("TASK-9").catch((e: unknown) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect(err).toMatchObject({ message: "task not found", status: 404 });
  });

  it("falls back to the status text", async () => {
    stubFetch(Response.json({}, { status: 500, statusText: "Internal Server Error" }));
    await expect(api.undo()).rejects.toMatchObject({ message: "Internal Server Error", status: 500 });
    stubFetch(new Response("oops", { status: 502, statusText: "Bad Gateway" }));
    await expect(api.prs()).rejects.toMatchObject({ message: "Bad Gateway" });
  });

  it("covers every endpoint", async () => {
    const fetch = stubFetch(Response.json({}));
    const calls: [() => Promise<unknown>, string, string][] = [
      [() => api.config("a/b"), "GET", "/api/config?repo=a%2Fb"],
      [() => api.updateTask("TASK-1", { priority: "high" }), "PATCH", "/api/tasks/TASK-1"],
      [() => api.checklist("TASK-1", { index: 0, checked: true }), "POST", "/api/tasks/TASK-1/checklist"],
      [() => api.approve(["TASK-1"]), "POST", "/api/tasks/approve"],
      [() => api.dismiss(["TASK-1"], "dup"), "POST", "/api/tasks/dismiss"],
      [() => api.requeue(["TASK-1"]), "POST", "/api/tasks/requeue"],
      [() => api.seen(["TASK-1"], false), "POST", "/api/tasks/seen"],
      [() => api.sync(), "POST", "/api/prs/sync"],
      [() => api.sync("a/b"), "POST", "/api/prs/sync"],
    ];
    for (const [call, method, path] of calls) {
      fetch.mockResolvedValueOnce(Response.json({}));
      await call();
      expect(fetch.mock.lastCall![0]).toBe(path);
      expect((fetch.mock.lastCall![1] as RequestInit).method).toBe(method);
    }
    const bodies = fetch.mock.calls.map((c) => (c[1] as RequestInit).body);
    expect(bodies).toContain(JSON.stringify({ ids: ["TASK-1"], seen: false }));
    expect(bodies).toContain(JSON.stringify({ repo: "" }));
    expect(bodies).toContain(JSON.stringify({ repo: "a/b" }));
  });

  it("keys all start with fury", () => {
    expect(keys.sidebar()).toEqual(["fury", "sidebar", ""]);
    expect(keys.sidebar("a/b")).toEqual(["fury", "sidebar", "a/b"]);
    expect(keys.config()).toEqual(["fury", "config", ""]);
    expect(keys.config("a/b")).toEqual(["fury", "config", "a/b"]);
    expect(keys.tasks({ q: "x" })).toEqual(["fury", "tasks", { q: "x" }]);
    expect(keys.task("TASK-1")).toEqual(["fury", "task", "TASK-1"]);
    expect(keys.prs()).toEqual(["fury", "prs", ""]);
    expect(keys.prs("a/b")).toEqual(["fury", "prs", "a/b"]);
  });
});
