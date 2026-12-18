import { useVirtualizer } from "@tanstack/react-virtual";
import { useEffect, useMemo, useRef, type ReactNode } from "react";
import { GroupHeader } from "./ui";

export type Group<T> = {
  key: string;
  label: string;
  dot?: ReactNode;
  items: T[];
  /** Shown in the header instead of items.length; a group with total > 0 shows even when its rows are hidden. */
  total?: number;
  onHeaderClick?: () => void;
};

type Entry<T> = { kind: "header"; group: Group<T> } | { kind: "row"; item: T };

/**
 * A virtualized list with group headers. Rows are 40px and headers 32px, as
 * in the design; the focused row is kept in view.
 */
export function GroupedList<T>(p: {
  groups: Group<T>[];
  getId: (t: T) => string;
  focusedId?: string;
  renderRow: (t: T) => ReactNode;
  empty: ReactNode;
  label: string;
}) {
  const entries = useMemo(() => {
    const out: Entry<T>[] = [];
    for (const g of p.groups) {
      if (g.items.length === 0 && !g.total) continue;
      out.push({ kind: "header", group: g });
      for (const item of g.items) out.push({ kind: "row", item });
    }
    return out;
  }, [p.groups]);
  const parent = useRef<HTMLDivElement>(null);
  const v = useVirtualizer({
    count: entries.length,
    getScrollElement: () => parent.current,
    estimateSize: (i) => (entries[i]?.kind === "header" ? 32 : 40),
    overscan: 12,
  });
  const { getId, focusedId } = p;
  useEffect(() => {
    if (!focusedId) return;
    const i = entries.findIndex((e) => e.kind === "row" && getId(e.item) === focusedId);
    if (i >= 0) v.scrollToIndex(i, { align: "auto" });
  }, [focusedId, entries, getId, v]);

  if (entries.length === 0) return <div className="flex-1 overflow-auto">{p.empty}</div>;
  return (
    <div ref={parent} className="min-h-0 flex-1 overflow-auto" role="list" aria-label={p.label}>
      <div style={{ height: v.getTotalSize(), position: "relative" }}>
        {v.getVirtualItems().map((vi) => {
          const e = entries[vi.index]!;
          return (
            <div
              key={vi.key}
              role={e.kind === "row" ? "listitem" : "presentation"}
              style={{ position: "absolute", top: 0, left: 0, right: 0, height: vi.size, transform: `translateY(${vi.start}px)` }}
            >
              {e.kind === "header" ? (
                <GroupHeader count={e.group.total ?? e.group.items.length} dot={e.group.dot} onClick={e.group.onHeaderClick}>
                  {e.group.label}
                </GroupHeader>
              ) : (
                p.renderRow(e.item)
              )}
            </div>
          );
        })}
      </div>
    </div>
  );
}
