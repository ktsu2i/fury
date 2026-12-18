import { render, screen } from "@testing-library/react";
import { it, expect } from "vitest";
import { Chip } from "./Chip";

it("tints a chip with its tone", () => {
  render(<Chip tone="#3fb950">Ready</Chip>);
  expect(screen.getByText("Ready")).toHaveStyle({ color: "#3fb950" });
});
