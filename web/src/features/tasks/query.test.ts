import { expect, it } from "vite-plus/test";
import type { Config } from "../config/config";
import {
  allowsStatus,
  buildTerms,
  joinSearch,
  parseTerms,
  splitSearch,
  taskQuery,
  words,
} from "./query";

const cfg: Config = {
  repos: ["org/app"],
  priorities: { default: "low", values: ["high", "low"] },
  labels: [{ name: "type", single: true, values: [{ name: "bug" }, { name: "test" }] }],
  views: [{ name: "Bugs", query: "type:bug" }],
};

it("puts the terms the dropdowns can show into them", () => {
  expect(parseTerms("type:bug Priority:high status:todo repo:org/app", cfg)).toEqual({
    repo: "org/app",
    filters: { type: "bug", priority: "high", status: "todo" },
    rest: "",
  });
  expect(
    parseTerms(
      'type:bug type:test -priority:low status:todo,done status:inbox priority:urgent area:x updated:<3d "type:bug" fix repo:org/app repo:org/web',
      cfg,
    ),
  ).toEqual({
    repo: "org/app",
    filters: { type: "bug" },
    rest: 'type:test -priority:low status:todo,done status:inbox priority:urgent area:x updated:<3d "type:bug" fix repo:org/web',
  });
  expect(parseTerms("type:bug", { ...cfg, labels: null })).toEqual({
    repo: "",
    filters: {},
    rest: "type:bug",
  });
  expect(parseTerms("type:bug repo:org/app")).toEqual({
    repo: "org/app",
    filters: {},
    rest: "type:bug",
  });
});

it("writes the terms back as a query", () => {
  expect(
    buildTerms({ repo: "org/app", filters: { type: "bug", priority: "" }, rest: "-area:x" }),
  ).toBe("-area:x type:bug repo:org/app");
  expect(buildTerms({ repo: "", filters: {}, rest: "" })).toBe("");
});

it("tells the searched words from the other terms", () => {
  expect(splitSearch('type:bug login -area:x "status:todo" fix')).toEqual({
    base: "type:bug -area:x",
    search: "login status:todo fix",
  });
  expect(joinSearch("type:bug", ' login  status:todo -x "" ')).toBe(
    'type:bug login "status:todo" "-x"',
  );
  expect(joinSearch("", "")).toBe("");
});

it("quotes each searched word", () => {
  expect(words(' a  "b" ')).toEqual(['"a"', '"b"']);
  expect(words("")).toEqual([]);
});

it("asks the Inbox for inbox tasks and Tasks for the rest", () => {
  const base = { view: "", filters: {}, search: "" };
  expect(taskQuery({ ...base, inbox: true, filters: { status: "todo" } })).toBe("status:inbox");
  expect(taskQuery({ ...base, inbox: false })).toBe("is:open,closed -status:inbox");
  expect(taskQuery({ ...base, inbox: false, view: "status:inbox" })).toBe(
    "is:open,closed status:inbox",
  );
  expect(taskQuery({ ...base, inbox: false, filters: { status: "done", type: "" } })).toBe(
    "status:done",
  );
});

it("tells which statuses a query matches", () => {
  expect(allowsStatus("status:inbox", "inbox")).toBe(true);
  expect(allowsStatus("status:inbox", "todo")).toBe(false);
  expect(allowsStatus("Status:todo,in-progress", "in_progress")).toBe(true);
  expect(allowsStatus("is:open,closed -status:inbox", "done")).toBe(true);
  expect(allowsStatus("is:open,closed -status:inbox", "inbox")).toBe(false);
  expect(allowsStatus("is:open", "dismissed")).toBe(false);
  expect(allowsStatus('type:bug "status:inbox"', "todo")).toBe(true);
  expect(allowsStatus("", "todo")).toBe(true);
});
