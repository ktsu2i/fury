import type { Sort, Sorting } from "../lib/sort";
import { css } from "./css";
import { Icon, icons } from "./Icon";

export function SortPicker<F extends string>({
  sorting,
  sort,
  onChange,
}: {
  sorting: Sorting<F>;
  sort: Sort<F>;
  onChange: (sort: Sort<F>) => void;
}) {
  const label = sort.desc ? "Descending" : "Ascending";
  return (
    <span className="ml-auto flex items-center gap-1.5">
      <select
        aria-label="Sort by"
        value={sort.field}
        onChange={(e) => onChange(sorting.pick(e.target.value))}
        className={css.field + " cursor-pointer pr-7 text-ink-soft"}
      >
        {sorting.fields.map(([f, text]) => (
          <option key={f} value={f}>
            {text}
          </option>
        ))}
      </select>
      <button
        type="button"
        aria-label={label}
        title={label + " (click to reverse)"}
        onClick={() => onChange({ ...sort, desc: !sort.desc })}
        className={css.btn + " " + css.quiet + " h-7 px-1.5"}
      >
        <Icon d={sort.desc ? icons.desc : icons.asc} />
      </button>
    </span>
  );
}
