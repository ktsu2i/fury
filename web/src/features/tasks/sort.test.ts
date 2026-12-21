import { expect, it } from "vite-plus/test";
import { type SortField, sortTasks, taskSorting } from "./sort";
import type { Task } from "./tasks";

const task = (id: string, t: Partial<Task>): Task => ({
  id,
  title: "",
  repo: "",
  status: "todo",
  priority: "",
  labels: null,
  revision: "",
  updated_at: "",
  ...t,
});
const a = task("TASK-10", {
  title: "beta",
  repo: "org/web",
  priority: "low",
  updated_at: "2026-01-02T00:00:00Z",
});
const b = task("TASK-2", {
  title: "Alpha",
  repo: "org/app",
  priority: "high",
  updated_at: "2026-01-03T00:00:00Z",
});
const c = task("TASK-9", { title: "gamma", repo: "org/app", priority: "none" });
const ids = (field: SortField, desc = false) =>
  sortTasks([a, b, c], { field, desc }, ["high", "low"]).map((t) => t.id);

it("orders by each field, numbers by value and ties as they came", () => {
  expect(ids("id")).toEqual(["TASK-2", "TASK-9", "TASK-10"]);
  expect(ids("id", true)).toEqual(["TASK-10", "TASK-9", "TASK-2"]);
  expect(ids("title")).toEqual(["TASK-2", "TASK-10", "TASK-9"]);
  expect(ids("repo")).toEqual(["TASK-2", "TASK-9", "TASK-10"]);
  expect(ids("repo", true)).toEqual(["TASK-10", "TASK-2", "TASK-9"]);
  expect(ids("priority")).toEqual(["TASK-2", "TASK-10", "TASK-9"]);
  expect(ids("updated", true)).toEqual(["TASK-2", "TASK-10", "TASK-9"]);
});

it("starts Updated newest first and the rest ascending", () => {
  expect(taskSorting.defaultSort).toEqual({ field: "updated", desc: true });
  expect(taskSorting.pick("id")).toEqual({ field: "id", desc: false });
});
