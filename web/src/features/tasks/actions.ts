import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api, keys } from "../../lib/api";
import { toast } from "../../components/Toast";

/** Write operations on tasks, with toasts and cache refresh. */
export function useTaskActions() {
  const qc = useQueryClient();
  const done = () => void qc.invalidateQueries({ queryKey: keys.all });
  const fail = (e: Error) => toast(e.message, { error: true });

  const undo = useMutation({
    mutationFn: api.undo,
    onSuccess: (r) => toast(`Undid ${r.tasks.length} task(s)`),
    onError: (e) => toast(e.message === "nothing to undo" ? "Nothing to undo" : e.message, { error: true }),
    onSettled: done,
  });
  const undoAction = { label: "Undo", run: () => undo.mutate() };

  const approve = useMutation({
    mutationFn: (ids: string[]) => api.approve(ids),
    onSuccess: (ts) => toast(ts.length === 1 ? `Approved ${ts[0]!.id}` : `Approved ${ts.length} tasks`, { action: undoAction }),
    onError: fail,
    onSettled: done,
  });
  const dismiss = useMutation({
    mutationFn: ({ ids, note }: { ids: string[]; note: string }) => api.dismiss(ids, note),
    onSuccess: (ts) => toast(ts.length === 1 ? `Dismissed ${ts[0]!.id}` : `Dismissed ${ts.length} tasks`, { action: undoAction }),
    onError: fail,
    onSettled: done,
  });
  const requeue = useMutation({
    mutationFn: (ids: string[]) => api.requeue(ids),
    onSuccess: (ts) => toast(`Moved ${ts.map((t) => t.id).join(", ")} back to Todo`, { action: undoAction }),
    onError: fail,
    onSettled: done,
  });
  const update = useMutation({
    mutationFn: ({ id, ...body }: { id: string; priority?: string; add_labels?: string[]; remove_labels?: string[] }) =>
      api.updateTask(id, body),
    onError: fail,
    onSettled: done,
  });
  const checklist = useMutation({
    mutationFn: ({ id, index, checked }: { id: string; index: number; checked: boolean }) => api.checklist(id, { index, checked }),
    onError: fail,
    onSettled: done,
  });
  const seen = useMutation({ mutationFn: (ids: string[]) => api.seen(ids, true), onSettled: done });

  return { approve, dismiss, requeue, update, checklist, seen, undo };
}
