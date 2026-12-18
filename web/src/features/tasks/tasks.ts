import { useData } from "../../lib/api";

export type Task = {
  id: string;
  title: string;
  body: string;
  notes: string;
  repo: string;
  status: string;
  priority: string;
  labels: string[] | null;
  revision: string;
  updated_at: string;
};

export const statuses = [
  "inbox",
  "todo",
  "in_progress",
  "in_review",
  "done",
  "dismissed",
];

/** An edit of `tasks`, guarded by the revisions they were read at. */
export function patch(tasks: Task[], fields: object) {
  return {
    ids: tasks.map((t) => t.id),
    revisions: Object.fromEntries(tasks.map((t) => [t.id, t.revision])),
    ...fields,
  };
}

/** Tasks matching a query, in one repository or all of them. */
export const useTasks = (q: string, repo: string) =>
  useData<Task[]>("tasks?" + new URLSearchParams({ q, repo }));

/** Every task of every repository, for counts and the repository filter. */
export const useAllTasks = (enabled: boolean) =>
  useData<Task[]>("tasks?q=is:open,closed", enabled);
