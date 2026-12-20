import { useData } from "../../lib/api";

/** Lists leave out the body and notes; useTask fetches them for one task. */
export type Task = {
  id: string;
  title: string;
  repo: string;
  status: string;
  priority: string;
  labels: string[] | null;
  revision: string;
  updated_at: string;
};

export type FullTask = Task & { body: string; notes: string };

/** Warnings name the files fury skipped because it could not read them. */
export type TaskList = { tasks: Task[]; warnings: string[] };

/** The number of tasks in each status, by repository. */
export type Counts = Record<string, Record<string, number>>;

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

export const useTask = (id = "") => useData<FullTask>("tasks/" + encodeURIComponent(id), !!id);

export const useCounts = (enabled: boolean) => useData<Counts>("counts", enabled);
