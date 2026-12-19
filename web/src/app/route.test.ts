import { expect, it } from "vite-plus/test";
import { parseRoute, routeURL } from "./route";

it("puts the page in the path and its query in q", () => {
  expect(routeURL("Inbox", "", "")).toBe("/");
  expect(routeURL("Tasks", "type:bug repo:org/app", "login")).toBe(
    "/tasks?q=type%3Abug+repo%3Aorg%2Fapp+login",
  );
  expect(routeURL("Pull Requests", "", "fix")).toBe("/pulls?q=fix");
});

it("reads the page, the query and the searched words of a URL", () => {
  expect(parseRoute("/", "")).toEqual({ page: "Inbox", base: "", search: "" });
  expect(parseRoute("/tasks/", "?q=type:bug+login")).toEqual({
    page: "Tasks",
    base: "type:bug",
    search: "login",
  });
  expect(parseRoute("/pulls", "?q=repo:org/app")).toEqual({
    page: "Pull Requests",
    base: "repo:org/app",
    search: "",
  });
  expect(parseRoute("/nowhere", "")).toEqual({ page: "Inbox", base: "", search: "" });
});
