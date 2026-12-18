import { useCallback, useMemo, useState } from "react";

/**
 * Focus and multi-selection over an ordered list of ids, shared by the Inbox
 * and Tasks screens. focusedId lives in the URL (sel) so reloads keep it.
 */
export function useSelection(ids: string[], sel: string | undefined, setSel: (id: string | undefined) => void) {
  const [checked, setChecked] = useState<Set<string>>(new Set());
  const focused = sel && ids.includes(sel) ? sel : ids[0];
  const index = focused ? ids.indexOf(focused) : -1;

  const move = useCallback(
    (delta: number) => {
      if (ids.length === 0) return;
      const i = Math.min(ids.length - 1, Math.max(0, index + delta));
      setSel(ids[i]);
    },
    [ids, index, setSel],
  );

  const toggle = useCallback((id: string) => {
    setChecked((s) => {
      const n = new Set(s);
      if (n.has(id)) n.delete(id);
      else n.add(id);
      return n;
    });
  }, []);

  const liveChecked = useMemo(() => new Set([...checked].filter((id) => ids.includes(id))), [checked, ids]);

  /** What an action applies to: the checked rows, else the focused one. */
  const targets = useCallback((): string[] => {
    if (liveChecked.size > 0) return ids.filter((id) => liveChecked.has(id));
    return focused ? [focused] : [];
  }, [liveChecked, ids, focused]);

  /** The row to focus once targets leave the list: the next one, else the previous. */
  const nextAfter = useCallback(
    (gone: string[]) => {
      const rest = new Set(gone);
      for (let i = index + 1; i < ids.length; i++) if (!rest.has(ids[i]!)) return ids[i];
      for (let i = index - 1; i >= 0; i--) if (!rest.has(ids[i]!)) return ids[i];
      return undefined;
    },
    [ids, index],
  );

  return { focused, checked: liveChecked, move, toggle, clear: () => setChecked(new Set()), targets, nextAfter };
}
