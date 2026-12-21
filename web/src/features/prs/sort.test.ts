import { expect, it } from "vite-plus/test";
import type { PR } from "./pulls";
import { prSorting, sortPulls } from "./sort";

const pr = (number: number, p: Partial<PR>): PR => ({
  repo: "",
  number,
  title: "",
  body: "",
  url: "",
  group: "",
  ci: "",
  review: "",
  mergeable: "",
  created_at: "",
  updated_at: "",
  ...p,
});
const a = pr(10, {
  title: "beta",
  repo: "org/web",
  created_at: "2026-01-01T00:00:00Z",
  updated_at: "2026-01-02T00:00:00Z",
});
const b = pr(2, {
  title: "Alpha",
  repo: "org/app",
  created_at: "2026-01-02T00:00:00Z",
  updated_at: "2026-01-03T00:00:00Z",
});
const c = pr(9, { title: "gamma", repo: "org/app", updated_at: "2026-01-01T00:00:00Z" });
const order = (field: Parameters<typeof prSorting.pick>[0], desc = false) =>
  sortPulls([a, b, c], { ...prSorting.pick(field), desc }).map((p) => p.number);

it("orders by each field", () => {
  expect(order("updated", true)).toEqual([2, 10, 9]);
  expect(order("created", true)).toEqual([2, 10, 9]);
  expect(order("number")).toEqual([2, 9, 10]);
  expect(order("title")).toEqual([2, 10, 9]);
  expect(order("repo")).toEqual([2, 9, 10]);
});

it("starts times newest first", () => {
  expect(prSorting.defaultSort).toEqual({ field: "updated", desc: true });
  expect(prSorting.pick("created")).toEqual({ field: "created", desc: true });
  expect(prSorting.pick("number")).toEqual({ field: "number", desc: false });
});
