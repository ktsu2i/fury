import type { Page } from "./Sidebar";

const paths = [
  ["Inbox", "/"],
  ["Tasks", "/tasks"],
  ["Pull Requests", "/pulls"],
] as const satisfies [Page, string][];

export function routePath(page: Page, view = "") {
  return view ? "/views/" + encodeURIComponent(view) : paths.find(([p]) => p === page)![1];
}

export function parseRoute(pathname: string): { page: Page; view: string } {
  const path = pathname.replace(/\/+$/, "") || "/";
  if (path.startsWith("/views/")) {
    const view = decode(path.slice("/views/".length));
    if (view) return { page: "Tasks", view };
  }
  const page = paths.find(([, p]) => p === path)?.[0];
  return { page: page ?? "Inbox", view: "" };
}

function decode(s: string) {
  try {
    return decodeURIComponent(s);
  } catch {
    return "";
  }
}
