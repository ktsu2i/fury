import { afterEach, expect, it } from "vite-plus/test";
import { sorting } from "./sort";

const s = sorting("test.sort", [
  ["updated", "Updated", true],
  ["id", "ID"],
] as const);

afterEach(() => localStorage.clear());

it("falls back to the first field", () => {
  expect(s.pick("nothing")).toEqual({ field: "updated", desc: true });
});

it("keeps the order for the next visit", () => {
  expect(s.saved()).toEqual(s.defaultSort);
  s.save({ field: "id", desc: false });
  expect(localStorage.getItem("test.sort")).toBe("id:asc");
  expect(s.saved()).toEqual({ field: "id", desc: false });
  localStorage.setItem("test.sort", "nothing:asc");
  expect(s.saved()).toEqual(s.defaultSort);
});
