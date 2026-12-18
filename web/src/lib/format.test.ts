import { describe, expect, it } from "vitest";
import { ago, clock, dateGroup, labelColor, repoColor, shortRepo } from "./format";

describe("format", () => {
  const now = new Date(2026, 11, 18, 12, 0, 0).getTime();
  it("ago", () => {
    expect(ago("", now)).toBe("");
    expect(ago("not a date", now)).toBe("");
    expect(ago(new Date(now - 10_000).toISOString(), now)).toBe("now");
    expect(ago(new Date(now + 60_000).toISOString(), now)).toBe("now");
    expect(ago(new Date(now - 10 * 60_000).toISOString(), now)).toBe("10m ago");
    expect(ago(new Date(now - 3 * 3_600_000).toISOString(), now)).toBe("3h ago");
    expect(ago(new Date(2026, 11, 17, 9).toISOString(), now)).toBe("yesterday");
    expect(ago(new Date(2026, 11, 14, 9).toISOString(), now)).toBe("4d ago");
    expect(ago(new Date(2026, 9, 5, 9).toISOString(), now)).toBe("2026/10/5");
  });
  it("ago defaults to the current time", () => {
    expect(ago(new Date(Date.now() - 5 * 60_000).toISOString())).toBe("5m ago");
  });
  it("dateGroup", () => {
    expect(dateGroup(new Date(2026, 11, 18, 1).toISOString(), now)).toBe("Today");
    expect(dateGroup(new Date(2026, 11, 17, 23).toISOString(), now)).toBe("Yesterday");
    expect(dateGroup(new Date(2026, 11, 13, 9).toISOString(), now)).toBe("This week");
    expect(dateGroup(new Date(2026, 10, 1).toISOString(), now)).toBe("Older");
    expect(dateGroup(new Date().toISOString())).toBe("Today");
  });
  it("repoColor is stable", () => {
    expect(repoColor("blog")).toBe(repoColor("blog"));
    expect(repoColor("")).toBe("#3E9BF2");
  });
  it("labelColor", () => {
    expect(labelColor("type:bug")).toBe("#E5484D");
    expect(labelColor("type:other")).toBe("#8A8F98");
    expect(labelColor("area:api")).toBe(repoColor("area"));
    expect(labelColor("")).toBe(repoColor(""));
  });
  it("shortRepo", () => {
    expect(shortRepo("acme/blog")).toBe("blog");
    expect(shortRepo("blog")).toBe("blog");
  });
  it("clock", () => {
    expect(clock(new Date(2026, 11, 18, 4, 5).toISOString())).toBe("12/18 04:05");
    expect(clock("nope")).toBe("");
  });
});
