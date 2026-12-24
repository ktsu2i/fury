import { useEffect, useRef, useState } from "react";
import { useIsMutating, useMutation, useQueryClient } from "@tanstack/react-query";
import { isStatusEdit, showRevisions, showStatus } from "../features/tasks/optimistic";
import type { Task } from "../features/tasks/tasks";
import { request, type Write } from "../lib/api";

type Input = { path: string; data: object; done?: () => void };

/**
 * Saves one write at a time. Status changes show at once and queue up, since
 * waiting for each save makes triage slow; any other write blocks the next.
 */
export function useWrite() {
  const client = useQueryClient();
  const writing = useRef(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<Error>();
  // A queued edit was made before the edits ahead of it gave its tasks new
  // revisions, which would look like a conflicting change from outside.
  const saved = useRef(new Map<string, string>());
  const saving = useIsMutating() > 0;
  const { mutate } = useMutation({
    scope: { id: "write" },
    mutationFn: async ({ path, data }: Input) => {
      const { revisions: seen } = data as { revisions?: Record<string, string> };
      if (!seen) return request(path, data);
      const revisions = Object.fromEntries(
        Object.entries(seen).map(([id, revision]) => [id, saved.current.get(id) ?? revision]),
      );
      const tasks = await request<Task[]>(path, { ...data, revisions });
      for (const t of tasks) saved.current.set(t.id, t.revision);
    },
    onMutate: async ({ data }) => {
      if (isStatusEdit(data)) await showStatus(client, data);
    },
    onError: setError,
    onSettled: async (_result, failure, { data, done }) => {
      // Reading the lists between queued writes would bring back tasks whose
      // change is not saved yet.
      if (client.isMutating() === 1) {
        showRevisions(client, saved.current);
        saved.current.clear();
        await client.invalidateQueries();
      }
      if (!isStatusEdit(data)) {
        writing.current = false;
        setBusy(false);
      }
      if (!failure) done?.();
    },
  });
  useEffect(() => {
    if (!saving) return;
    const warn = (e: BeforeUnloadEvent) => e.preventDefault();
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  }, [saving]);
  const write: Write = (path, data, done) => {
    if (!isStatusEdit(data)) {
      if (writing.current) return;
      writing.current = true;
      setBusy(true);
    }
    setError(undefined);
    mutate({ path, data, done });
  };
  return { write, busy, saving, error, reset: () => setError(undefined) };
}
