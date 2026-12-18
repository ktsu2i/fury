import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { task } from "../../test/fakes";
import { TaskRow } from "./TaskRow";

const levels = ["high", "medium", "low"];

describe("TaskRow", () => {
  it("shows the task and opens it on click", async () => {
    const onClick = vi.fn();
    const t = task(1, { labels: ["type:bug", "area:api", "extra:x"], repository: "acme/blog" });
    const { container } = render(<TaskRow task={t} levels={levels} focused={false} onClick={onClick} extra={<i>note</i>} />);
    const row = container.firstElementChild!;
    expect(row).toHaveTextContent("TASK-1");
    expect(row).toHaveTextContent("blog");
    expect(row).toHaveTextContent("note");
    expect(screen.getByText("type:bug")).toBeInTheDocument();
    expect(screen.queryByText("extra:x")).not.toBeInTheDocument();
    expect(screen.queryByRole("checkbox")).not.toBeInTheDocument();
    expect(row).not.toHaveAttribute("aria-current");
    expect(row).toHaveClass("hover:bg-[#141517]");
    await userEvent.click(row);
    expect(onClick).toHaveBeenCalledOnce();
  });

  it("marks focus, checks and unseen", async () => {
    const onClick = vi.fn();
    const onCheck = vi.fn();
    const t = task(2, { unseen: true });
    const { container, rerender } = render(<TaskRow task={t} levels={levels} focused checked onClick={onClick} onCheck={onCheck} showUnread />);
    const row = container.firstElementChild!;
    expect(row).toHaveAttribute("aria-current", "true");
    expect(row).toHaveClass("bg-focus");
    expect(screen.getByLabelText("Unseen")).toBeInTheDocument();
    const box = screen.getByRole("checkbox", { name: "Select TASK-2" });
    expect(box).toHaveAttribute("aria-checked", "true");
    expect(box.querySelector("svg")).not.toBeNull();
    await userEvent.click(box);
    expect(onCheck).toHaveBeenCalledOnce();
    expect(onClick).not.toHaveBeenCalled();

    rerender(<TaskRow task={{ ...t, unseen: false }} levels={levels} focused={false} checked onClick={onClick} onCheck={onCheck} showUnread />);
    expect(row).toHaveClass("bg-[#18181B]");
    expect(screen.queryByLabelText("Unseen")).not.toBeInTheDocument();

    rerender(<TaskRow task={t} levels={levels} focused={false} onClick={onClick} onCheck={onCheck} />);
    expect(screen.getByRole("checkbox")).toHaveAttribute("aria-checked", "false");
    expect(screen.getByRole("checkbox").querySelector("svg")).toBeNull();
  });
});
