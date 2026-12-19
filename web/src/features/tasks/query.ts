import type { Config } from "../config/config";
import { statuses } from "./tasks";

// Each word is quoted, so "status:todo" or "-x" is looked for as written
// rather than read as a filter.
export function words(search: string) {
  return search
    .split(/\s+/)
    .map((w) => w.replaceAll('"', ""))
    .filter(Boolean)
    .map((w) => `"${w}"`);
}

export function fromView(query: string, cfg: Config) {
  const options: Record<string, string[]> = {
    status: statuses.filter((s) => s !== "inbox"),
    priority: cfg.priorities.values,
    ...Object.fromEntries((cfg.labels ?? []).map((g) => [g.name, g.values.map((v) => v.name)])),
  };
  const filters: Record<string, string> = {};
  const rest: string[] = [];
  for (const term of query.match(/(?:[^\s"]+|"[^"]*")+/g) ?? []) {
    const m = /^([^\s:"-][^\s:"]*):([^\s,"]+)$/.exec(term);
    const [, k = "", value = ""] = m ?? [];
    const key = k.toLowerCase();
    if (options[key]?.includes(value) && !(key in filters)) {
      filters[key] = value;
    } else {
      rest.push(term);
    }
  }
  return { filters, rest: rest.join(" ") };
}

// The Inbox has its own page, so Tasks leaves inbox tasks out unless a saved
// view asks for a status itself.
export function taskQuery({
  inbox,
  view,
  filters,
  search,
}: {
  inbox: boolean;
  view: string;
  filters: Record<string, string>;
  search: string;
}) {
  return [
    inbox ? "status:inbox" : filters.status ? "" : "is:open,closed",
    !inbox && !filters.status && !/(^|\s)-?status:/i.test(view) ? "-status:inbox" : "",
    view,
    ...Object.entries(filters)
      .filter(([k, v]) => v && !(inbox && k === "status"))
      .map(([k, v]) => `${k}:${v}`),
    ...words(search),
  ]
    .filter(Boolean)
    .join(" ");
}
