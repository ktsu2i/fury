import { expect, it } from "vitest";
import type { Config } from "../config/config";
import { fromView, taskQuery, words } from "./query";

const cfg: Config = {
  repos: ["org/app"],
  priorities: { default: "low", values: ["high", "low"] },
  labels: [
    { name: "type", single: true, values: [{ name: "bug" }, { name: "test" }] },
  ],
  views: [{ name: "Bugs", query: "type:bug" }],
};

it("puts the terms of a saved view the dropdowns can show into them", () => {
  expect(fromView("type:bug Priority:high status:todo", cfg)).toEqual({
    filters: { type: "bug", priority: "high", status: "todo" },
    rest: "",
  });
  // Anything else stays in the view's own query, as written.
  expect(
    fromView(
      'type:bug type:test -priority:low status:todo,done status:inbox priority:urgent area:x updated:<3d "type:bug" fix repo:org/app',
      cfg,
    ),
  ).toEqual({
    filters: { type: "bug" },
    rest: 'type:test -priority:low status:todo,done status:inbox priority:urgent area:x updated:<3d "type:bug" fix repo:org/app',
  });
  expect(fromView("type:bug", { ...cfg, labels: null })).toEqual({
    filters: {},
    rest: "type:bug",
  });
});

it("quotes each searched word", () => {
  expect(words(' a  "b" ')).toEqual(['"a"', '"b"']);
  expect(words("")).toEqual([]);
});

it("asks the Inbox for inbox tasks and Tasks for the rest", () => {
  const base = { view: "", filters: {}, search: "" };
  expect(taskQuery({ ...base, inbox: true, filters: { status: "todo" } })).toBe(
    "status:inbox",
  );
  expect(taskQuery({ ...base, inbox: false })).toBe("is:open,closed -status:inbox");
  expect(taskQuery({ ...base, inbox: false, view: "status:inbox" })).toBe(
    "is:open,closed status:inbox",
  );
  expect(
    taskQuery({ ...base, inbox: false, filters: { status: "done", type: "" } }),
  ).toBe("status:done");
});
