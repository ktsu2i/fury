import { expect, it } from "vitest";
import { parseRoute, routeURL } from "./route";

it("maps each page and query to a URL, keeping the other parameters", () => {
  expect(routeURL("Inbox", "", "")).toBe("/");
  expect(routeURL("Tasks", "", "?q=old")).toBe("/tasks");
  expect(routeURL("Tasks", "type:bug", "?repo=org/app")).toBe("/tasks?repo=org%2Fapp&q=type%3Abug");
  expect(routeURL("Pull Requests", "type:bug", "?repo=org/app&q=old")).toBe(
    "/pulls?repo=org%2Fapp",
  );
});

it("reads the page and the query of a URL", () => {
  expect(parseRoute("/", "?q=type:bug")).toEqual({ page: "Inbox", q: "" });
  expect(parseRoute("/tasks/", "")).toEqual({ page: "Tasks", q: "" });
  expect(parseRoute("/tasks", "?q=type%3Abug")).toEqual({ page: "Tasks", q: "type:bug" });
  expect(parseRoute("/pulls", "")).toEqual({ page: "Pull Requests", q: "" });
  expect(parseRoute("/nowhere", "")).toEqual({ page: "Inbox", q: "" });
});
