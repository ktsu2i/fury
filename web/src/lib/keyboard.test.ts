import { fireEvent, renderHook } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { keyName, useKeys } from "./keyboard";

const ev = (key: string, o: KeyboardEventInit = {}) => new KeyboardEvent("keydown", { key, ...o });

describe("keyName", () => {
  it("names keys with modifiers", () => {
    expect(keyName(ev("J"))).toBe("j");
    expect(keyName(ev("z", { metaKey: true }))).toBe("mod+z");
    expect(keyName(ev("z", { ctrlKey: true }))).toBe("mod+z");
    expect(keyName(ev("x", { altKey: true }))).toBe("alt+x");
    expect(keyName(ev("?", { shiftKey: true }))).toBe("?");
    expect(keyName(ev("ArrowDown", { shiftKey: true }))).toBe("shift+ArrowDown");
    expect(keyName(ev("Escape"))).toBe("Escape");
  });
});

describe("useKeys", () => {
  it("calls the bound handler and prevents the default", () => {
    const j = vi.fn();
    renderHook(() => useKeys({ j }));
    const e = ev("j", { cancelable: true });
    window.dispatchEvent(e);
    expect(j).toHaveBeenCalledWith(e);
    expect(e.defaultPrevented).toBe(true);
  });

  it("ignores unbound keys", () => {
    const j = vi.fn();
    renderHook(() => useKeys({ j }));
    const e = ev("k", { cancelable: true });
    window.dispatchEvent(e);
    expect(j).not.toHaveBeenCalled();
    expect(e.defaultPrevented).toBe(false);
  });

  it("uses the latest map", () => {
    const first = vi.fn();
    const second = vi.fn();
    const { rerender } = renderHook(({ fn }) => useKeys({ j: fn }), { initialProps: { fn: first } });
    rerender({ fn: second });
    fireEvent.keyDown(window, { key: "j" });
    expect(first).not.toHaveBeenCalled();
    expect(second).toHaveBeenCalledOnce();
  });

  it("ignores keys while typing, except Escape", () => {
    const j = vi.fn();
    const Escape = vi.fn();
    renderHook(() => useKeys({ j, Escape }));
    for (const tag of ["input", "textarea", "select"]) {
      const el = document.body.appendChild(document.createElement(tag));
      fireEvent.keyDown(el, { key: "j" });
      fireEvent.keyDown(el, { key: "Escape" });
      el.remove();
    }
    const editable = document.body.appendChild(document.createElement("div"));
    Object.defineProperty(editable, "isContentEditable", { value: true });
    fireEvent.keyDown(editable, { key: "j" });
    editable.remove();
    expect(j).not.toHaveBeenCalled();
    expect(Escape).toHaveBeenCalledTimes(3);

    const plain = document.body.appendChild(document.createElement("div"));
    fireEvent.keyDown(plain, { key: "j" });
    plain.remove();
    expect(j).toHaveBeenCalledOnce();
  });

  it("does nothing when disabled and unbinds on unmount", () => {
    const j = vi.fn();
    const { rerender, unmount } = renderHook(({ on }) => useKeys({ j }, on), { initialProps: { on: false } });
    fireEvent.keyDown(window, { key: "j" });
    expect(j).not.toHaveBeenCalled();
    rerender({ on: true });
    fireEvent.keyDown(window, { key: "j" });
    expect(j).toHaveBeenCalledOnce();
    unmount();
    fireEvent.keyDown(window, { key: "j" });
    expect(j).toHaveBeenCalledOnce();
  });
});
