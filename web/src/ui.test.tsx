import { render, screen } from "@testing-library/react";
import { it, expect } from "vitest";
import {
  Chip,
  Priority,
  StatusMark,
  statusTone,
  ago,
  day,
  hue,
  labelColor,
  short,
  title,
} from "./ui";

it("formats relative times and date groups", () => {
  const now = new Date("2026-12-18T12:00:00Z");
  const before = (s: number) => new Date(now.getTime() - s * 1000).toISOString();
  expect(ago(undefined, now.getTime())).toBe("");
  expect(ago(before(10), now.getTime())).toBe("just now");
  expect(ago(before(300), now.getTime())).toBe("5 min. ago");
  expect(ago(before(7200), now.getTime())).toBe("2 hr. ago");
  expect(ago(before(86400), now.getTime())).toBe("yesterday");
  const local = new Date(2026, 11, 18, 12);
  const at = (days: number) =>
    new Date(local.getTime() - days * 86400e3).toISOString();
  expect(day(at(0), local)).toBe("Today");
  expect(day(at(1), local)).toBe("Yesterday");
  expect(day(at(3), local)).toBe("This week");
  expect(day(at(30), local)).toBe("Earlier");
  expect(day(undefined, local)).toBe("Earlier");
});

it("gives labels and repos stable colors and readable names", () => {
  expect(labelColor("type:bug")).toBe("#e5484d");
  expect(labelColor("area:auth")).toBe(hue("area:auth"));
  expect(hue("org/app")).toBe(hue("org/app"));
  expect(short("org/app")).toBe("app");
  expect(title("in_progress")).toBe("In Progress");
  expect(statusTone("inbox").color).toBe("#a78bfa");
  expect(statusTone("unknown").color).toBe("#8a8f98");
});

it("draws priority, status and chips", () => {
  render(
    <>
      <Priority value="urgent" />
      <StatusMark status="done" />
      <StatusMark status="in_progress" />
      <StatusMark status="in_review" />
      <StatusMark status="dismissed" />
      <StatusMark status="unknown" />
      <Chip tone="#3fb950">Ready</Chip>
    </>,
  );
  expect(screen.getByRole("img", { name: "Priority urgent" })).toBeVisible();
  expect(screen.getByText("Ready")).toHaveStyle({ color: "#3fb950" });
});
