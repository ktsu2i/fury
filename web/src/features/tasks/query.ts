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

const term = /(?:[^\s"]+|"[^"]*")+/g;

export type Terms = { repo: string; filters: Record<string, string>; rest: string };

// The terms the repository and filter dropdowns can show move into them, and
// the rest stays as written. Without the config no dropdown term is known yet.
export function parseTerms(query: string, cfg?: Config): Terms {
  const options: Record<string, string[]> = cfg
    ? {
        status: statuses.filter((s) => s !== "inbox"),
        priority: cfg.priorities.values,
        ...Object.fromEntries((cfg.labels ?? []).map((g) => [g.name, g.values.map((v) => v.name)])),
      }
    : {};
  let repo = "";
  const filters: Record<string, string> = {};
  const rest: string[] = [];
  for (const t of query.match(term) ?? []) {
    const m = /^([^\s:"-][^\s:"]*):([^\s,"]+)$/.exec(t);
    const [, k = "", value = ""] = m ?? [];
    const key = k.toLowerCase();
    if (key === "repo" && !repo) {
      repo = value;
    } else if (options[key]?.includes(value) && !(key in filters)) {
      filters[key] = value;
    } else {
      rest.push(t);
    }
  }
  return { repo, filters, rest: rest.join(" ") };
}

export function buildTerms({ repo, filters, rest }: Terms) {
  return [
    rest,
    ...Object.entries(filters)
      .filter(([, v]) => v)
      .map(([k, v]) => `${k}:${v}`),
    repo && "repo:" + repo,
  ]
    .filter(Boolean)
    .join(" ");
}

// A plain word stands for itself in a query; any other word is quoted, so
// it is searched for as written.
export function splitSearch(q: string) {
  const base: string[] = [];
  const search: string[] = [];
  for (const t of q.match(term) ?? []) {
    if (/^"[^"]*"$/.test(t)) search.push(t.slice(1, -1));
    else if (/^[^:"-][^:"]*$/.test(t)) search.push(t);
    else base.push(t);
  }
  return { base: base.join(" "), search: search.join(" ") };
}

export function joinSearch(base: string, search: string) {
  const plain = search
    .split(/\s+/)
    .map((w) => w.replaceAll('"', ""))
    .filter(Boolean)
    .map((w) => (/^[^:-][^:]*$/.test(w) ? w : `"${w}"`));
  return [base, ...plain].filter(Boolean).join(" ");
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

/** Whether q's status: and is: terms, in the server's filter syntax, match a status. */
export function allowsStatus(q: string, status: string) {
  const group = ["done", "dismissed"].includes(status) ? "closed" : "open";
  return (q.match(term) ?? []).every((t) => {
    const [, not, key, value] = /^(-?)(status|is):(.+)$/i.exec(t) ?? [];
    if (!key || !value) return true;
    const values = value.toLowerCase().replaceAll('"', "").replaceAll("-", "_").split(",");
    return values.includes(key.toLowerCase() === "is" ? group : status) === !not;
  });
}
