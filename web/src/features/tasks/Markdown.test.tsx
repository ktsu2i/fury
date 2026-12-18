import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { Markdown } from "./Markdown";

const body = `# One
## Two
### Three

Some [link](https://example.com) and \`code\`.

- plain

1. first

- [ ] todo
- [x] done

\`\`\`go
fmt.Println()
\`\`\`

<b>raw</b>
`;

describe("Markdown", () => {
  it("renders the elements a task body uses", () => {
    const { container } = render(<Markdown text={body} />);
    expect(container.querySelectorAll("h3")).toHaveLength(3);
    expect(screen.getByRole("link", { name: "link" })).toHaveAttribute("target", "_blank");
    expect(screen.getByText("code")).toHaveClass("font-mono");
    expect(screen.getByText("fmt.Println()")).toHaveClass("language-go");
    expect(container.querySelector("ol")).toHaveClass("pl-5");
    const lists = container.querySelectorAll("ul");
    expect(lists[0]).toHaveClass("pl-5");
    expect(lists[1]).toHaveClass("list-none");
    expect(screen.getByText("plain").closest("li")).not.toHaveClass("flex");
    expect(container.querySelector("b")).toBeNull();
    const boxes = screen.getAllByRole("checkbox");
    expect(boxes.map((b) => (b as HTMLInputElement).checked)).toEqual([false, true]);
    expect(boxes[0]).toBeDisabled();
  });

  it("toggles checklist items by index", async () => {
    const onToggle = vi.fn();
    render(<Markdown text={"- [ ] a\n- [x] b"} onToggle={onToggle} />);
    const boxes = screen.getAllByRole("checkbox");
    await userEvent.click(boxes[1]!);
    expect(onToggle).toHaveBeenCalledWith(1, false);
    await userEvent.click(boxes[0]!);
    expect(onToggle).toHaveBeenCalledWith(0, true);
  });
});
