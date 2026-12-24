import { QueryClient } from "@tanstack/react-query";
import { expect, it } from "vite-plus/test";
import { isStatusEdit, showStatus } from "./optimistic";
import type { Task } from "./tasks";

const task = (id: string, status: string): Task => ({
  id,
  title: id,
  repo: "org/app",
  status,
  priority: "low",
  labels: null,
  revision: "r1",
  updated_at: "2026-01-01T00:00:00Z",
});

it("tells status changes from other edits", () => {
  expect(isStatusEdit({ ids: ["TASK-1"], status: "todo", revisions: {} })).toBe(true);
  expect(isStatusEdit({ ids: ["TASK-1"], note: "hi", status: "todo" })).toBe(false);
  expect(isStatusEdit({ title: "New", status: "todo" })).toBe(false);
  expect(isStatusEdit({ ids: ["TASK-1"], priority: "low" })).toBe(false);
});

it("moves tasks within the lists and counts that are loaded", async () => {
  const client = new QueryClient();
  const inbox = ["tasks?" + new URLSearchParams({ q: "status:inbox", repo: "" })];
  const all = ["tasks?" + new URLSearchParams({ q: "is:open,closed", repo: "" })];
  const [one, two, three] = [
    task("TASK-1", "inbox"),
    task("TASK-2", "inbox"),
    task("TASK-3", "todo"),
  ];
  client.setQueryData(inbox, { tasks: [one, two], warnings: [] });
  client.setQueryData(all, { tasks: [one, two, three], warnings: [] });
  void client.prefetchQuery({ queryKey: ["tasks?q=x"], queryFn: () => new Promise(() => {}) });
  await showStatus(client, { ids: ["TASK-1", "TASK-3"], status: "todo" });
  expect(client.getQueryData(["counts"])).toBeUndefined();
  expect(client.getQueryData(inbox)).toEqual({ tasks: [two], warnings: [] });
  expect(client.getQueryData(all)).toEqual({
    tasks: [{ ...one, status: "todo", updated_at: expect.any(String) }, two, three],
    warnings: [],
  });
  client.setQueryData(["counts"], { "org/app": { inbox: 1, todo: 2 } });
  await showStatus(client, { ids: ["TASK-2"], status: "done" });
  expect(client.getQueryData(["counts"])).toEqual({ "org/app": { inbox: 0, todo: 2, done: 1 } });
  client.setQueryData(["counts"], {});
  await showStatus(client, { ids: ["TASK-3"], status: "done" });
  expect(client.getQueryData(["counts"])).toEqual({ "org/app": { todo: -1, done: 1 } });
});
