import { useState } from "react";

// A field marked true is a time, which starts newest first.
type SortField<F extends string> = readonly [F, string, boolean?];
export type SortFields<F extends string> = readonly [SortField<F>, ...SortField<F>[]];
export type Sort<F extends string = string> = { field: F; desc: boolean };

export type Sorting<F extends string> = {
  fields: SortFields<F>;
  defaultSort: Sort<F>;
  pick: (name: string) => Sort<F>;
  saved: () => Sort<F>;
  save: (sort: Sort<F>) => void;
};

export function sorting<F extends string>(key: string, fields: SortFields<F>): Sorting<F> {
  const find = (name?: string) => fields.find(([f]) => f === name);
  const pick = (name: string) => {
    const [field, , desc = false] = find(name) ?? fields[0];
    return { field, desc };
  };
  const defaultSort = pick(fields[0][0]);
  return {
    fields,
    defaultSort,
    pick,
    saved() {
      const [name, dir] = (localStorage.getItem(key) ?? "").split(":");
      const field = find(name)?.[0];
      return field ? { field, desc: dir === "desc" } : defaultSort;
    },
    save(sort) {
      localStorage.setItem(key, sort.field + ":" + (sort.desc ? "desc" : "asc"));
    },
  };
}

export function useSort<F extends string>(s: Sorting<F>) {
  const [sort, setSort] = useState(s.saved);
  return [
    sort,
    (next: Sort<F>) => {
      s.save(next);
      setSort(next);
    },
  ] as const;
}

type Compare<T> = (a: T, b: T) => number;

export const text: Compare<string> = (a, b) =>
  a.localeCompare(b, undefined, { numeric: true, sensitivity: "base" });

export const time = (iso?: string) => Date.parse(iso ?? "") || 0;

export function sortBy<T, F extends string>(
  items: T[],
  sort: Sort<F>,
  compare: Record<F, Compare<T>>,
) {
  const by = compare[sort.field];
  return items.toSorted((a, b) => (sort.desc ? by(b, a) : by(a, b)));
}
