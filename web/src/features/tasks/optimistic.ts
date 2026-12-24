import type { QueryClient } from "@tanstack/react-query";
import { allowsStatus } from "./query";
import type { Counts, Task, TaskList } from "./tasks";

export type StatusEdit = { ids: string[]; status: string; revisions?: Record<string, string> };

export function isStatusEdit(data: object): data is StatusEdit {
  return (
    "status" in data &&
    "ids" in data &&
    Object.keys(data).every((k) => ["ids", "status", "revisions"].includes(k))
  );
}

const lists = {
  predicate: ({ queryKey }: { queryKey: readonly unknown[] }) =>
    String(queryKey[0]).startsWith("tasks?"),
};

/** Shows a status change in the cached lists and counts before it is saved. */
export async function showStatus(client: QueryClient, { ids, status }: StatusEdit) {
  // An answer already on its way would bring the old status back.
  await Promise.all([
    client.cancelQueries(lists),
    client.cancelQueries({ queryKey: ["counts"], exact: true }),
  ]);
  const changing = new Set(ids);
  const moved = new Map<string, Task>();
  for (const [[path], list] of client.getQueriesData<TaskList>(lists)) {
    if (!list) continue;
    const q = new URLSearchParams(String(path).slice("tasks?".length)).get("q")!;
    const stays = allowsStatus(q, status);
    const updated_at = new Date().toISOString();
    client.setQueryData<TaskList>([path], {
      ...list,
      tasks: list.tasks.flatMap((t) => {
        if (!changing.has(t.id) || t.status === status) return [t];
        moved.set(t.id, t);
        return stays ? [{ ...t, status, updated_at }] : [];
      }),
    });
  }
  client.setQueryData<Counts>(["counts"], (counts) => {
    if (!counts) return counts;
    const next = structuredClone(counts);
    for (const t of moved.values()) {
      const byStatus = (next[t.repo] ??= {});
      byStatus[t.status] = (byStatus[t.status] ?? 0) - 1;
      byStatus[status] = (byStatus[status] ?? 0) + 1;
    }
    return next;
  });
}

/** Gives the cached lists the revisions a save produced, so the next edit does not conflict. */
export function showRevisions(client: QueryClient, revisions: Map<string, string>) {
  client.setQueriesData<TaskList>(
    lists,
    (list) =>
      list && {
        ...list,
        tasks: list.tasks.map((t) => {
          const revision = revisions.get(t.id);
          return revision ? { ...t, revision } : t;
        }),
      },
  );
}
