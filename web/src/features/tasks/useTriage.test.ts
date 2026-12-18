import { act, renderHook } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { useSelection } from "./useTriage";

function setup(ids: string[], sel?: string) {
  const setSel = vi.fn();
  const view = renderHook(({ ids, sel }) => useSelection(ids, sel, setSel), { initialProps: { ids, sel } });
  return { ...view, setSel };
}

describe("useSelection", () => {
  it("focuses sel when present, else the first id", () => {
    expect(setup(["a", "b"], "b").result.current.focused).toBe("b");
    expect(setup(["a", "b"], "z").result.current.focused).toBe("a");
    expect(setup([]).result.current.focused).toBeUndefined();
  });

  it("moves within bounds", () => {
    const { result, setSel } = setup(["a", "b", "c"], "b");
    result.current.move(1);
    expect(setSel).toHaveBeenLastCalledWith("c");
    result.current.move(-5);
    expect(setSel).toHaveBeenLastCalledWith("a");
    result.current.move(5);
    expect(setSel).toHaveBeenLastCalledWith("c");
  });

  it("does not move in an empty list", () => {
    const { result, setSel } = setup([]);
    result.current.move(1);
    expect(setSel).not.toHaveBeenCalled();
  });

  it("targets checked rows in list order, else the focused one", () => {
    const { result, rerender } = setup(["a", "b", "c"], "a");
    expect(result.current.targets()).toEqual(["a"]);
    act(() => {
      result.current.toggle("c");
      result.current.toggle("b");
      result.current.toggle("x");
    });
    expect(result.current.targets()).toEqual(["b", "c"]);
    act(() => result.current.toggle("b"));
    expect(result.current.targets()).toEqual(["c"]);
    // Checked rows that leave the list no longer count.
    rerender({ ids: ["a", "b"], sel: "a" });
    expect(result.current.checked.size).toBe(0);
    expect(result.current.targets()).toEqual(["a"]);
    act(() => result.current.toggle("b"));
    act(() => result.current.clear());
    expect(result.current.checked.size).toBe(0);
    rerender({ ids: [], sel: undefined });
    expect(result.current.targets()).toEqual([]);
  });

  it("nextAfter picks the next remaining row, else the previous", () => {
    const { result } = setup(["a", "b", "c", "d"], "b");
    expect(result.current.nextAfter(["b"])).toBe("c");
    expect(result.current.nextAfter(["b", "c"])).toBe("d");
    expect(result.current.nextAfter(["b", "c", "d"])).toBe("a");
    expect(result.current.nextAfter(["a", "b", "c", "d"])).toBeUndefined();
  });
});
