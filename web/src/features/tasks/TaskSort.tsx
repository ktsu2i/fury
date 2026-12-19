import { css } from "../../ui/css";
import { Icon, icons } from "../../ui/Icon";
import { pick, type Sort, sortFields } from "./sort";

/**
 * The order of a task list, at the end of its filters: a field to sort by
 * and a button that reverses the direction. Groups stay as they are; rows
 * are ordered within each.
 */
export function TaskSort({ sort, onChange }: { sort: Sort; onChange: (sort: Sort) => void }) {
  const label = sort.desc ? "Descending" : "Ascending";
  return (
    <span className="ml-auto flex items-center gap-1.5">
      <select
        aria-label="Sort by"
        value={sort.field}
        onChange={(e) => onChange(pick(e.target.value))}
        className={css.field + " cursor-pointer pr-7 text-ink-soft"}
      >
        {sortFields.map(([f, text]) => (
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
