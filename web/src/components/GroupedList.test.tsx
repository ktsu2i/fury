import { render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { GroupedList, type Group } from "./GroupedList";

type Item = { id: string };
const groups: Group<Item>[] = [
  { key: "a", label: "A", items: [{ id: "1" }, { id: "2" }] },
  { key: "b", label: "B", items: [] },
  { key: "c", label: "C", items: [], total: 4, dot: "#fff" },
];

describe("GroupedList", () => {
  it("renders headers and rows, skipping empty groups", () => {
    render(<GroupedList label="Things" groups={groups} getId={(i) => i.id} renderRow={(i) => <span>row {i.id}</span>} empty="none" />);
    const list = screen.getByRole("list", { name: "Things" });
    expect(list).toHaveTextContent("A2");
    expect(list).toHaveTextContent("C4");
    expect(list).not.toHaveTextContent("B");
    expect(screen.getAllByRole("listitem").map((e) => e.textContent)).toEqual(["row 1", "row 2"]);
  });

  it("shows empty when nothing is in any group", () => {
    render(<GroupedList label="Things" groups={[groups[1]!]} getId={(i) => i.id} renderRow={() => null} empty="none" />);
    expect(screen.queryByRole("list")).not.toBeInTheDocument();
    expect(screen.getByText("none")).toBeInTheDocument();
  });

  it("scrolls the focused row into view", async () => {
    const many: Group<Item>[] = [{ key: "a", label: "A", items: Array.from({ length: 100 }, (_, i) => ({ id: String(i) })) }];
    // The virtualizer clamps scrolling to scrollHeight, which jsdom leaves at 0.
    vi.spyOn(HTMLElement.prototype, "scrollHeight", "get").mockReturnValue(10_000);
    const scrollTo = vi.spyOn(Element.prototype, "scrollTo");
    const props = { label: "Things", groups: many, getId: (i: Item) => i.id, renderRow: () => null, empty: "none" };
    const { rerender } = render(<GroupedList {...props} />);
    rerender(<GroupedList {...props} focusedId="missing" />);
    const scrolledDown = () => scrollTo.mock.calls.some(([o]) => ((o as ScrollToOptions).top ?? 0) > 0);
    expect(scrolledDown()).toBe(false);
    rerender(<GroupedList {...props} focusedId="80" />);
    await waitFor(() => expect(scrolledDown()).toBe(true));
    vi.restoreAllMocks();
  });
});
