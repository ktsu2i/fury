import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vite-plus/test";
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
    expect(boxes[0]).not.toBeChecked();
    expect(boxes[1]).toBeChecked();
    expect(boxes[0]).toBeDisabled();
  });

  it("toggles checklist items by source line", async () => {
    const onToggle = vi.fn();
    const text = [
      "- [ ] a",
      "",
      "1. [x] b",
      "",
      "> - [ ] quoted",
      "",
      "    - [ ] code",
      "",
      "- [ ] c",
    ].join("\n");
    render(<Markdown text={text} onToggle={onToggle} />);
    const [a, b, quoted, c, ...rest] = screen.getAllByRole("checkbox");
    expect(rest).toHaveLength(0);
    await userEvent.click(a!);
    await userEvent.click(b!);
    await userEvent.click(quoted!);
    await userEvent.click(c!);
    expect(onToggle.mock.calls).toEqual([
      [1, true],
      [3, false],
      [5, true],
      [9, true],
    ]);
  });
});
