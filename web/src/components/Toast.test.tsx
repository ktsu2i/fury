import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { toast, Toaster } from "./Toast";

describe("Toaster", () => {
  it("shows toasts for four seconds, at most three at a time", () => {
    vi.useFakeTimers();
    render(<Toaster />);
    act(() => {
      toast("one");
      toast("two");
      toast("three");
      toast("four", { error: true });
    });
    expect(screen.queryByText("one")).not.toBeInTheDocument();
    expect(screen.getByText("two")).toBeInTheDocument();
    expect(screen.getByText("four")).toHaveClass("text-[#F0C4C6]");
    act(() => vi.advanceTimersByTime(4000));
    expect(screen.queryByText("two")).not.toBeInTheDocument();
    expect(screen.queryByText("four")).not.toBeInTheDocument();
  });

  it("runs a toast's action", async () => {
    const run = vi.fn();
    render(<Toaster />);
    act(() => toast("Approved TASK-1", { action: { label: "Undo", run } }));
    await userEvent.click(screen.getByRole("button", { name: "Undo" }));
    expect(run).toHaveBeenCalledOnce();
  });
});
