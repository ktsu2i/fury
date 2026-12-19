import { afterEach, expect, it } from "vitest";
import { defaultSort, pick, saveSort, savedSort, type SortField, sortTasks } from "./sort";
import type { Task } from "./tasks";

const task = (id: string, t: Partial<Task>): Task => ({
  id,
  title: "",
  body: "",
  notes: "",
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

afterEach(() => localStorage.clear());

it("orders by each field, numbers by value and ties as they came", () => {
  expect(ids("id")).toEqual(["TASK-2", "TASK-9", "TASK-10"]);
  expect(ids("id", true)).toEqual(["TASK-10", "TASK-9", "TASK-2"]);
  expect(ids("title")).toEqual(["TASK-2", "TASK-10", "TASK-9"]);
  expect(ids("repo")).toEqual(["TASK-2", "TASK-9", "TASK-10"]);
  expect(ids("repo", true)).toEqual(["TASK-10", "TASK-2", "TASK-9"]);
  // A priority the config does not name comes last.
  expect(ids("priority")).toEqual(["TASK-2", "TASK-10", "TASK-9"]);
  // A task with no time counts as the oldest.
  expect(ids("updated", true)).toEqual(["TASK-2", "TASK-10", "TASK-9"]);
});

it("starts Updated newest first and the rest ascending", () => {
  expect(pick("updated")).toEqual({ field: "updated", desc: true });
  expect(pick("id")).toEqual({ field: "id", desc: false });
  expect(pick("nothing")).toEqual(defaultSort);
});

it("keeps the order for the next visit", () => {
  expect(savedSort()).toEqual(defaultSort);
  saveSort({ field: "priority", desc: false });
  expect(savedSort()).toEqual({ field: "priority", desc: false });
  localStorage.setItem("fury.sort", "nothing:asc");
  expect(savedSort()).toEqual(defaultSort);
});
