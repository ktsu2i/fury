import { type Sort, sortBy, sorting, text, time } from "../../lib/sort";
import type { Task } from "./tasks";

export const taskSorting = sorting("fury.sort", [
  ["updated", "Updated", true],
  ["id", "ID"],
  ["priority", "Priority"],
  ["title", "Title"],
  ["repo", "Repository"],
] as const);

export type SortField = (typeof taskSorting.fields)[number][0];

export function sortTasks(tasks: Task[], sort: Sort<SortField>, priorities: string[]) {
  const rank = (p: string) => {
    const i = priorities.indexOf(p);
    return i < 0 ? priorities.length : i;
  };
  return sortBy(tasks, sort, {
    updated: (a, b) => time(a.updated_at) - time(b.updated_at),
    id: (a, b) => text(a.id, b.id),
    priority: (a, b) => rank(a.priority) - rank(b.priority),
    title: (a, b) => text(a.title, b.title),
    repo: (a, b) => text(a.repo, b.repo),
  });
}
