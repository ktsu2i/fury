import { describe, expect, it } from "vitest";
import { ago, dateGroup } from "./format";

describe("format", () => {
  const now = new Date(2026, 11, 18, 12, 0, 0).getTime();
  it("ago", () => {
    expect(ago(new Date(now - 10 * 60_000).toISOString(), now)).toBe("10m ago");
    expect(ago(new Date(now - 3 * 3_600_000).toISOString(), now)).toBe("3h ago");
    expect(ago(new Date(2026, 11, 17, 9).toISOString(), now)).toBe("yesterday");
    expect(ago(new Date(2026, 11, 14, 9).toISOString(), now)).toBe("4d ago");
  });
  it("dateGroup", () => {
    expect(dateGroup(new Date(2026, 11, 18, 1).toISOString(), now)).toBe("Today");
    expect(dateGroup(new Date(2026, 11, 17, 23).toISOString(), now)).toBe("Yesterday");
    expect(dateGroup(new Date(2026, 11, 13, 9).toISOString(), now)).toBe("This week");
    expect(dateGroup(new Date(2026, 10, 1).toISOString(), now)).toBe("Older");
  });
});
