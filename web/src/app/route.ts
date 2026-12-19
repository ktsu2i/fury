import { joinSearch, splitSearch } from "../features/tasks/query";
import type { Page } from "./Sidebar";

const paths = [
  ["Inbox", "/"],
  ["Tasks", "/tasks"],
  ["Pull Requests", "/pulls"],
] as const satisfies [Page, string][];

export function routeURL(page: Page, base: string, search: string) {
  const q = joinSearch(base, search);
  return paths.find(([p]) => p === page)![1] + (q ? "?" + new URLSearchParams({ q }) : "");
}

export function parseRoute(pathname: string, search: string) {
  const path = pathname.replace(/\/+$/, "") || "/";
  const page: Page = paths.find(([, p]) => p === path)?.[0] ?? "Inbox";
  return { page, ...splitSearch(new URLSearchParams(search).get("q") ?? "") };
}
