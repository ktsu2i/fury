import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { config } from "../../test/fakes";
import { DismissDialog, LabelMenu, PriorityMenu } from "./Menus";

const levels = ["high", "medium", "low"];

describe("PriorityMenu", () => {
  it("lists levels and picks one by click", async () => {
    const onPick = vi.fn();
    const onOpenChange = vi.fn();
    render(
      <PriorityMenu open levels={levels} current="medium" onPick={onPick} onOpenChange={onOpenChange}>
        <button type="button">Priority</button>
      </PriorityMenu>,
    );
    const items = screen.getAllByRole("menuitem");
    expect(items.map((i) => i.textContent)).toEqual(["high1", "mediumCurrent2", "low3"]);
    await userEvent.click(items[2]!);
    expect(onPick).toHaveBeenCalledWith("low");
    expect(onOpenChange).toHaveBeenCalledWith(false);
  });

  it("picks a level with a number key while open", () => {
    const onPick = vi.fn();
    const onOpenChange = vi.fn();
    const { rerender } = render(
      <PriorityMenu open={false} levels={levels} current="medium" onPick={onPick} onOpenChange={onOpenChange}>
        <button type="button">Priority</button>
      </PriorityMenu>,
    );
    fireEvent.keyDown(window, { key: "1" });
    expect(onPick).not.toHaveBeenCalled();
    rerender(
      <PriorityMenu open levels={levels} current="medium" onPick={onPick} onOpenChange={onOpenChange}>
        <button type="button">Priority</button>
      </PriorityMenu>,
    );
    fireEvent.keyDown(window, { key: "4" });
    fireEvent.keyDown(window, { key: "0" });
    fireEvent.keyDown(window, { key: "a" });
    expect(onPick).not.toHaveBeenCalled();
    fireEvent.keyDown(window, { key: "1" });
    expect(onPick).toHaveBeenCalledWith("high");
    expect(onOpenChange).toHaveBeenCalledWith(false);
  });
});

describe("LabelMenu", () => {
  it("toggles labels", async () => {
    const onToggle = vi.fn();
    render(
      <LabelMenu open groups={config.labels} current={["type:bug"]} onToggle={onToggle} onOpenChange={() => {}}>
        <button type="button">Labels</button>
      </LabelMenu>,
    );
    const bug = screen.getByRole("menuitemcheckbox", { name: /bug/ });
    const docs = screen.getByRole("menuitemcheckbox", { name: /docs/ });
    expect(bug).toHaveAttribute("aria-checked", "true");
    expect(docs).toHaveAttribute("aria-checked", "false");
    await userEvent.click(bug);
    expect(onToggle).toHaveBeenCalledWith("type:bug", false);
    await userEvent.click(docs);
    expect(onToggle).toHaveBeenCalledWith("type:docs", true);
  });

  it("says when no labels are defined", () => {
    render(
      <LabelMenu open groups={[]} current={[]} onToggle={() => {}} onOpenChange={() => {}}>
        <button type="button">Labels</button>
      </LabelMenu>,
    );
    expect(screen.getByText("No labels defined in fury.yaml")).toBeInTheDocument();
  });
});

describe("DismissDialog", () => {
  function setup(count = 1) {
    const onConfirm = vi.fn();
    const onOpenChange = vi.fn();
    const view = render(<DismissDialog open count={count} onConfirm={onConfirm} onOpenChange={onOpenChange} />);
    return { ...view, onConfirm, onOpenChange };
  }

  it("confirms the trimmed reason with Enter", async () => {
    const { onConfirm, onOpenChange } = setup();
    expect(screen.getByRole("dialog", { name: "Dismiss task" })).toBeInTheDocument();
    const note = screen.getByLabelText("Reason (optional)");
    await userEvent.type(note, " dup {Shift>}{Enter}{/Shift}x");
    expect(onConfirm).not.toHaveBeenCalled();
    fireEvent.keyDown(note, { key: "Enter", isComposing: true });
    expect(onConfirm).not.toHaveBeenCalled();
    await userEvent.type(note, "{Enter}");
    expect(onConfirm).toHaveBeenCalledWith("dup \nx");
    expect(onOpenChange).toHaveBeenCalledWith(false);
  });

  it("confirms with the button and cancels", async () => {
    const { onConfirm, onOpenChange } = setup(3);
    expect(screen.getByRole("dialog", { name: "Dismiss 3 tasks" })).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: /Cancel/ }));
    expect(onOpenChange).toHaveBeenCalledWith(false);
    expect(onConfirm).not.toHaveBeenCalled();
    await userEvent.click(screen.getByRole("button", { name: /^Dismiss/ }));
    expect(onConfirm).toHaveBeenCalledWith("");
  });

  it("clears the reason when reopened", async () => {
    const { rerender } = setup();
    await userEvent.type(screen.getByLabelText("Reason (optional)"), "old");
    rerender(<DismissDialog open={false} count={1} onConfirm={() => {}} onOpenChange={() => {}} />);
    rerender(<DismissDialog open count={1} onConfirm={() => {}} onOpenChange={() => {}} />);
    expect(screen.getByLabelText("Reason (optional)")).toHaveValue("");
  });
});
