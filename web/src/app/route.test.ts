import { expect, it } from "vitest";
import { parseRoute, routePath } from "./route";

it("maps each page and view to a path and back", () => {
  expect(routePath("Inbox")).toBe("/");
  expect(routePath("Tasks")).toBe("/tasks");
  expect(routePath("Pull Requests")).toBe("/pulls");
  expect(routePath("Tasks", "My bugs/web")).toBe("/views/My%20bugs%2Fweb");
  expect(parseRoute("/")).toEqual({ page: "Inbox", view: "" });
  expect(parseRoute("/tasks/")).toEqual({ page: "Tasks", view: "" });
  expect(parseRoute("/pulls")).toEqual({ page: "Pull Requests", view: "" });
  expect(parseRoute("/views/My%20bugs%2Fweb")).toEqual({ page: "Tasks", view: "My bugs/web" });
});

it("falls back to the inbox on an unknown path", () => {
  expect(parseRoute("/nowhere")).toEqual({ page: "Inbox", view: "" });
  expect(parseRoute("/views/%E0")).toEqual({ page: "Inbox", view: "" });
  expect(parseRoute("/views/")).toEqual({ page: "Inbox", view: "" });
});
