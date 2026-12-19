import { act, renderHook } from "@testing-library/react";
import { afterEach, expect, it } from "vitest";
import { applyTheme, savedTheme, useTheme } from "./theme";

afterEach(() => {
  localStorage.clear();
  applyTheme("system");
});

it("falls back to the system theme", () => {
  expect(savedTheme()).toBe("system");
  localStorage.setItem("fury.theme", "sepia");
  expect(savedTheme()).toBe("system");
  localStorage.setItem("fury.theme", "light");
  expect(savedTheme()).toBe("light");
});

it("cycles the theme, keeping the choice", () => {
  const { result } = renderHook(() => useTheme());
  expect(result.current[0]).toBe("system");
  const order = [];
  for (let i = 0; i < 3; i++) {
    act(() => result.current[1]());
    order.push([result.current[0], document.documentElement.dataset.theme]);
  }
  expect(order).toEqual([
    ["light", "light"],
    ["dark", "dark"],
    ["system", undefined],
  ]);
  expect(localStorage.getItem("fury.theme")).toBe("system");
});
