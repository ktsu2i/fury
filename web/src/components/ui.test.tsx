import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { Button, Chip, Empty, GroupHeader, Icon, Kbd, LabelChip, Logo, PaneHeader, PriorityBars } from "./ui";

const lit = (svg: Element) => [...svg.querySelectorAll("rect")].filter((r) => r.getAttribute("fill") === "#E4E4E7").length;

describe("ui", () => {
  it("Logo", () => {
    render(<Logo size={32} />);
    expect(screen.getByRole("img", { name: "fury logo" })).toHaveAttribute("width", "32");
  });

  it("Kbd", () => {
    render(
      <>
        <Kbd>A</Kbd>
        <Kbd inverted>B</Kbd>
      </>,
    );
    expect(screen.getByText("A")).toHaveClass("text-[#A0A5AD]");
    expect(screen.getByText("B")).toHaveClass("text-bg");
  });

  it("Chip and LabelChip", () => {
    render(
      <>
        <Chip>plain</Chip>
        <Chip color="#fff" border="#000">
          custom
        </Chip>
        <LabelChip label="type:bug" />
      </>,
    );
    expect(screen.getByText("plain")).toHaveStyle({ color: "#B4B8BF" });
    expect(screen.getByText("plain").querySelector("span")).toBeNull();
    expect(screen.getByText("custom")).toHaveStyle({ color: "#fff", borderColor: "#000" });
    expect(screen.getByText("type:bug").querySelector("span")).toHaveStyle({ background: "#E5484D" });
  });

  it("PriorityBars lights bars by rank", () => {
    const levels = ["high", "medium", "low"];
    const { container, rerender } = render(<PriorityBars priority="high" levels={levels} />);
    const svg = () => container.querySelector("svg")!;
    expect(screen.getByRole("img", { name: "priority high" })).toBeInTheDocument();
    expect(lit(svg())).toBe(3);
    rerender(<PriorityBars priority="medium" levels={levels} />);
    expect(lit(svg())).toBe(2);
    rerender(<PriorityBars priority="low" levels={levels} />);
    expect(lit(svg())).toBe(1);
    rerender(<PriorityBars priority="unknown" levels={levels} />);
    expect(lit(svg())).toBe(3);
    rerender(<PriorityBars priority="only" levels={["only"]} />);
    expect(lit(svg())).toBe(3);
    rerender(<PriorityBars priority="x" levels={[]} />);
    expect(lit(svg())).toBe(3);
  });

  it("Icon", () => {
    const { container } = render(<Icon d="M0 0" className="spin" />);
    const svg = container.querySelector("svg")!;
    expect(svg).toHaveAttribute("width", "16");
    expect(svg).toHaveClass("spin");
  });

  it("Button", async () => {
    const onClick = vi.fn();
    render(
      <>
        <Button onClick={onClick}>Outline</Button>
        <Button kind="primary" title="go">
          Primary
        </Button>
        <Button kind="ghost" disabled>
          Ghost
        </Button>
      </>,
    );
    await userEvent.click(screen.getByRole("button", { name: "Outline" }));
    expect(onClick).toHaveBeenCalledOnce();
    expect(screen.getByRole("button", { name: "Outline" })).toHaveClass("border-edge");
    expect(screen.getByRole("button", { name: "Primary" })).toHaveAttribute("title", "go");
    expect(screen.getByRole("button", { name: "Ghost" })).toBeDisabled();
  });

  it("PaneHeader and Empty", () => {
    render(
      <>
        <PaneHeader>head</PaneHeader>
        <Empty>nothing</Empty>
      </>,
    );
    expect(screen.getByRole("banner")).toHaveTextContent("head");
    expect(screen.getByText("nothing")).toBeInTheDocument();
  });

  it("GroupHeader", async () => {
    const onClick = vi.fn();
    const { container } = render(
      <>
        <GroupHeader count={3} dot="#f00">
          Static
        </GroupHeader>
        <GroupHeader dot={<i data-testid="dot" />} onClick={onClick}>
          Clickable
        </GroupHeader>
      </>,
    );
    expect(screen.getByText("Static")).toHaveTextContent("Static3");
    expect(container.querySelector("span[aria-hidden]")).toHaveStyle({ background: "#f00" });
    expect(screen.getByTestId("dot")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Clickable" }));
    expect(onClick).toHaveBeenCalledOnce();
  });
});
