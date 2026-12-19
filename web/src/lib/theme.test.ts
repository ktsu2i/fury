import { act, renderHook } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vite-plus/test";
import { applyTheme, savedTheme, useTheme } from "./theme";

afterEach(() => {
  localStorage.clear();
  applyTheme();
});

function system(dark: boolean) {
  const query = Object.assign(new EventTarget(), { matches: dark });
  vi.stubGlobal("matchMedia", () => query);
  return (next: boolean) => {
    query.matches = next;
    query.dispatchEvent(new Event("change"));
  };
}

it("reads only a light or dark choice", () => {
  expect(savedTheme()).toBeUndefined();
  localStorage.setItem("fury.theme", "sepia");
  expect(savedTheme()).toBeUndefined();
  localStorage.setItem("fury.theme", "light");
  expect(savedTheme()).toBe("light");
});

it("shows the system's theme until one is chosen", () => {
  const change = system(true);
  const { result } = renderHook(() => useTheme());
  expect(result.current[0]).toBe("dark");
  act(() => change(false));
  expect(result.current[0]).toBe("light");
});

it("keeps a choice that differs from the system", () => {
  system(false);
  const { result } = renderHook(() => useTheme());
  act(() => result.current[1]());
  expect(result.current[0]).toBe("dark");
  expect(document.documentElement.dataset.theme).toBe("dark");
  expect(localStorage.getItem("fury.theme")).toBe("dark");
  act(() => result.current[1]());
  expect(result.current[0]).toBe("light");
  expect(document.documentElement.dataset.theme).toBeUndefined();
  expect(localStorage.getItem("fury.theme")).toBeNull();
});
