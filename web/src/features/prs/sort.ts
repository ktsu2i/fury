import { type Sort, sortBy, sorting, text, time } from "../../lib/sort";
import type { PR } from "./pulls";

export const prSorting = sorting("fury.prSort", [
  ["updated", "Updated", true],
  ["created", "Created", true],
  ["number", "Number"],
  ["title", "Title"],
  ["repo", "Repository"],
] as const);

type Field = (typeof prSorting.fields)[number][0];

export function sortPulls(pulls: PR[], sort: Sort<Field>) {
  return sortBy(pulls, sort, {
    updated: (a, b) => time(a.updated_at) - time(b.updated_at),
    created: (a, b) => time(a.created_at) - time(b.created_at),
    number: (a, b) => a.number - b.number,
    title: (a, b) => text(a.title, b.title),
    repo: (a, b) => text(a.repo, b.repo),
  });
}
