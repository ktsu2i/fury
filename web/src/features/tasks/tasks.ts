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

/** Warnings name the files fury skipped because it could not read them. */
export type TaskList = { tasks: Task[]; warnings: string[] };

export const statuses = ["inbox", "todo", "in_progress", "in_review", "done", "dismissed"];

export function patch(tasks: Task[], fields: object) {
  return {
    ids: tasks.map((t) => t.id),
    revisions: Object.fromEntries(tasks.map((t) => [t.id, t.revision])),
    ...fields,
  };
}

export const useTasks = (q: string, repo: string) =>
  useData<TaskList>("tasks?" + new URLSearchParams({ q, repo }));

/** Every task of every repository, for counts and the repository filter. */
export const useAllTasks = (enabled: boolean) =>
  useData<TaskList>("tasks?q=is:open,closed", enabled);
