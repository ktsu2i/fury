import { render, screen } from "@testing-library/react";
import { it, expect } from "vite-plus/test";
import { hue } from "../../lib/color";
import { labelColor } from "./labels";
import { Priority } from "./Priority";
import { StatusMark, statusTone } from "./status";

it("colors labels and statuses", () => {
  expect(labelColor("type:bug")).toBe("var(--color-bad)");
  expect(labelColor("area:auth")).toBe(hue("area:auth"));
  expect(statusTone("inbox").color).toBe("var(--color-violet)");
  expect(statusTone("unknown").color).toBe("var(--color-mute)");
});

it("draws priority and status marks", () => {
  render(
    <>
      <Priority value="urgent" />
      <StatusMark status="done" />
      <StatusMark status="in_progress" />
      <StatusMark status="in_review" />
      <StatusMark status="dismissed" />
      <StatusMark status="unknown" />
    </>,
  );
  expect(screen.getByRole("img", { name: "Priority urgent" })).toBeVisible();
});
