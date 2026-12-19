import { it, expect } from "vite-plus/test";
import { hue } from "./color";
import { ago, day, repoWidth, short, title } from "./format";

it("formats relative times and date groups", () => {
  const now = new Date("2026-12-18T12:00:00Z");
  const before = (s: number) => new Date(now.getTime() - s * 1000).toISOString();
  expect(ago(undefined, now.getTime())).toBe("");
  expect(ago(before(10), now.getTime())).toBe("just now");
  expect(ago(before(300), now.getTime())).toBe("5 min. ago");
  expect(ago(before(7200), now.getTime())).toBe("2 hr. ago");
  expect(ago(before(86400), now.getTime())).toBe("yesterday");
  const local = new Date(2026, 11, 18, 12);
  const at = (days: number) => new Date(local.getTime() - days * 86400e3).toISOString();
  expect(day(at(0), local)).toBe("Today");
  expect(day(at(1), local)).toBe("Yesterday");
  expect(day(at(3), local)).toBe("This week");
  expect(day(at(30), local)).toBe("Earlier");
  expect(day(undefined, local)).toBe("Earlier");
});

it("gives names stable colors and readable forms", () => {
  expect(hue("org/app")).toBe(hue("org/app"));
  expect(short("org/app")).toBe("app");
  expect(repoWidth([])).toBe("0ch");
  expect(repoWidth(["org/app", "org/infra"])).toBe("5ch");
  expect(repoWidth(["org/observability-pipeline"])).toBe("16ch");
  expect(title("in_progress")).toBe("In Progress");
});
