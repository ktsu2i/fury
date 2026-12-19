import type { Task } from "./tasks";

/** The fields a task list can be ordered by, with the text shown for each. */
export const sortFields = [
  ["updated", "Updated"],
  ["id", "ID"],
  ["priority", "Priority"],
  ["title", "Title"],
  ["repo", "Repository"],
] as const;

export type SortField = (typeof sortFields)[number][0];
export type Sort = { field: SortField; desc: boolean };

/** The server's own order: the most recently updated first. */
export const defaultSort: Sort = { field: "updated", desc: true };

/** The field named `name`, if it is one. */
const toField = (name: string) => sortFields.find(([f]) => f === name)?.[0];

/**
 * The order a field starts in when it is picked: the newest first for
 * Updated, otherwise ascending (the lowest ID, the most urgent priority, A
 * to Z). A name that is no field picks Updated.
 */
export function pick(name: string): Sort {
  const field = toField(name) ?? "updated";
  return { field, desc: field === "updated" };
}

const sortKey = "fury.sort";

/** The order kept from the last visit, or the default. */
export function savedSort(): Sort {
  const [name = "", dir] = (localStorage.getItem(sortKey) ?? "").split(":");
  const field = toField(name);
  return field ? { field, desc: dir === "desc" } : defaultSort;
}

export function saveSort(sort: Sort) {
  localStorage.setItem(sortKey, sort.field + ":" + (sort.desc ? "desc" : "asc"));
}

const text = (a: string, b: string) =>
  a.localeCompare(b, undefined, { numeric: true, sensitivity: "base" });

/**
 * `tasks` in `sort`'s order. Priorities follow the configured list, and one
 * it does not name comes after them. Ties keep the order they came in.
 */
export function sortTasks(tasks: Task[], sort: Sort, priorities: string[]) {
  const rank = (p: string) => {
    const i = priorities.indexOf(p);
    return i < 0 ? priorities.length : i;
  };
  const time = (t: Task) => Date.parse(t.updated_at ?? "") || 0;
  const compare: Record<SortField, (a: Task, b: Task) => number> = {
    updated: (a, b) => time(a) - time(b),
    id: (a, b) => text(a.id, b.id),
    priority: (a, b) => rank(a.priority) - rank(b.priority),
    title: (a, b) => text(a.title, b.title),
    repo: (a, b) => text(a.repo, b.repo),
  };
  const by = compare[sort.field];
  return tasks.toSorted((a, b) => (sort.desc ? by(b, a) : by(a, b)));
}
