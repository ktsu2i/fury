import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { QueryBar } from "./QueryBar";

describe("QueryBar", () => {
  it("applies the typed query on Enter", async () => {
    const onSubmit = vi.fn();
    render(<QueryBar value="status:inbox" defaultQuery="status:inbox" onSubmit={onSubmit} />);
    const input = screen.getByLabelText("Query");
    await userEvent.clear(input);
    await userEvent.type(input, "  type:bug {Enter}");
    expect(onSubmit).toHaveBeenCalledWith("type:bug");
    expect(input).not.toHaveFocus();
  });

  it("applies the default query when the input is empty", async () => {
    const onSubmit = vi.fn();
    render(<QueryBar value="type:bug" defaultQuery="status:inbox" onSubmit={onSubmit} />);
    await userEvent.clear(screen.getByLabelText("Query"));
    await userEvent.type(screen.getByLabelText("Query"), "{Enter}");
    expect(onSubmit).toHaveBeenCalledWith("status:inbox");
  });

  it("restores the applied query on Escape and ignores other keys", async () => {
    const onSubmit = vi.fn();
    render(<QueryBar value="status:inbox" defaultQuery="status:inbox" onSubmit={onSubmit} />);
    const input = screen.getByLabelText("Query");
    await userEvent.type(input, " x{Escape}");
    expect(input).toHaveValue("status:inbox");
    expect(input).not.toHaveFocus();
    expect(onSubmit).not.toHaveBeenCalled();
  });

  it("ignores Enter while composing", () => {
    const onSubmit = vi.fn();
    render(<QueryBar value="status:inbox" defaultQuery="status:inbox" onSubmit={onSubmit} />);
    fireEvent.keyDown(screen.getByLabelText("Query"), { key: "Enter", isComposing: true });
    expect(onSubmit).not.toHaveBeenCalled();
  });

  it("follows a new applied value", () => {
    const { rerender } = render(<QueryBar value="a" defaultQuery="a" onSubmit={() => {}} />);
    rerender(<QueryBar value="b" defaultQuery="a" onSubmit={() => {}} />);
    expect(screen.getByLabelText("Query")).toHaveValue("b");
  });

  it("toggles is:unseen", async () => {
    const onSubmit = vi.fn();
    const { rerender } = render(<QueryBar value="status:inbox" defaultQuery="status:inbox" onSubmit={onSubmit} />);
    const chip = screen.getByRole("button", { name: "Unseen" });
    expect(chip).toHaveAttribute("aria-pressed", "false");
    await userEvent.click(chip);
    expect(onSubmit).toHaveBeenLastCalledWith("status:inbox is:unseen");
    rerender(<QueryBar value="status:inbox  is:unseen" defaultQuery="status:inbox" onSubmit={onSubmit} />);
    expect(chip).toHaveAttribute("aria-pressed", "true");
    await userEvent.click(chip);
    expect(onSubmit).toHaveBeenLastCalledWith("status:inbox");
  });
});
