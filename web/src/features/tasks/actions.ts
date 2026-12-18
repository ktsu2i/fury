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
    onSuccess: (r) => toast(`${r.tasks.length}件を元に戻しました`),
    onError: (e) => toast(e.message === "nothing to undo" ? "元に戻す操作はありません" : e.message, { error: true }),
    onSettled: done,
  });
  const undoAction = { label: "元に戻す", run: () => undo.mutate() };

  const approve = useMutation({
    mutationFn: (ids: string[]) => api.approve(ids),
    onSuccess: (ts) => toast(ts.length === 1 ? `${ts[0]!.id} を採用しました` : `${ts.length}件を採用しました`, { action: undoAction }),
    onError: fail,
    onSettled: done,
  });
  const dismiss = useMutation({
    mutationFn: ({ ids, note }: { ids: string[]; note: string }) => api.dismiss(ids, note),
    onSuccess: (ts) => toast(ts.length === 1 ? `${ts[0]!.id} を却下しました` : `${ts.length}件を却下しました`, { action: undoAction }),
    onError: fail,
    onSettled: done,
  });
  const requeue = useMutation({
    mutationFn: (ids: string[]) => api.requeue(ids),
    onSuccess: (ts) => toast(`${ts.map((t) => t.id).join(", ")} をTodoに戻しました`, { action: undoAction }),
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
