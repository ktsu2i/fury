import type { ReactNode } from "react";
import { title } from "../../lib/format";
import { css } from "../../ui/css";
import { Filter } from "../../ui/Filter";
import type { Config } from "../config/config";
import { statuses } from "./tasks";

/**
 * The dropdowns above a task list: repository, then status (not in the
 * Inbox, which is all one status), priority and each label group, with the
 * list's order at the end.
 */
export function TaskFilters({
  inbox,
  cfg,
  repoFilter,
  filters,
  onChange,
  sort,
}: {
  inbox: boolean;
  cfg?: Config;
  repoFilter: ReactNode;
  /** The dropdowns' values by query key; empty or missing is unset. */
  filters: Record<string, string>;
  onChange: (filters: Record<string, string>) => void;
  /** The sort control, which "Clear filters" leaves alone. */
  sort: ReactNode;
}) {
  const by = (key: string) => ({
    value: filters[key] ?? "",
    onChange: (v: string) => onChange({ ...filters, [key]: v }),
  });
  return (
    <div className={css.filters}>
      {repoFilter}
      {!inbox && (
        <Filter
          label="Filter by status"
          all="Any status"
          options={statuses.filter((s) => s !== "inbox").map((s) => [s, title(s)])}
          {...by("status")}
        />
      )}
      {cfg && (
        <Filter
          label="Filter by priority"
          all="Any priority"
          options={cfg.priorities.values.map((p) => [p, title(p)])}
          {...by("priority")}
        />
      )}
      {cfg?.labels?.map((g) => (
        <Filter
          key={g.name}
          label={"Filter by " + g.name}
          all={"Any " + g.name}
          options={g.values.map((v) => v.name)}
          {...by(g.name)}
        />
      ))}
      {Object.values(filters).some(Boolean) && (
        <button
          type="button"
          className="cursor-pointer border-0 bg-transparent p-0 text-xs text-mute hover:text-ink"
          onClick={() => onChange({})}
        >
          Clear filters
        </button>
      )}
      {sort}
    </div>
  );
}
