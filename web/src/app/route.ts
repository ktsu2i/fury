import type { Page } from "./Sidebar";

const paths = [
  ["Inbox", "/"],
  ["Tasks", "/tasks"],
  ["Pull Requests", "/pulls"],
] as const satisfies [Page, string][];

export function routeURL(page: Page, q: string, search: string) {
  const params = new URLSearchParams(search);
  if (page === "Tasks" && q) params.set("q", q);
  else params.delete("q");
  const query = params.toString();
  return paths.find(([p]) => p === page)![1] + (query ? "?" + query : "");
}

export function parseRoute(pathname: string, search: string): { page: Page; q: string } {
  const path = pathname.replace(/\/+$/, "") || "/";
  const page = paths.find(([, p]) => p === path)?.[0] ?? "Inbox";
  const q = page === "Tasks" ? (new URLSearchParams(search).get("q") ?? "") : "";
  return { page, q };
}
