import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { CIIcon, ciInfo } from "./ci";

describe("ci", () => {
  it("ciInfo falls back to none", () => {
    expect(ciInfo("failure").label).toBe("CI failed");
    expect(ciInfo("weird").label).toBe("No CI");
  });

  it("CIIcon is labelled unless decorative", () => {
    const { container, rerender } = render(<CIIcon state="pending" />);
    expect(screen.getByRole("img", { name: "CI running" })).toBeInTheDocument();
    rerender(<CIIcon state="success" decorative />);
    expect(screen.queryByRole("img")).not.toBeInTheDocument();
    expect(container.querySelector("svg")).toHaveAttribute("aria-hidden", "true");
  });
});
