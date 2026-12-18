import { css } from "./css";

/**
 * One of the dropdowns above a list that narrows it: by repository, status,
 * priority or a label group. Empty means no narrowing, and a set filter is
 * outlined so it stands out from the rest.
 */
export function Filter({
  label,
  all,
  options,
  value,
  onChange,
}: {
  label: string;
  /** The choice that narrows nothing, e.g. "All repositories". */
  all: string;
  /** Values, or [value, text] pairs where the text differs. */
  options: (string | [string, string])[];
  value: string;
  onChange: (value: string) => void;
}) {
  return (
    <select
      aria-label={label}
      value={value}
      onChange={(e) => onChange(e.target.value)}
      className={
        css.field +
        " max-w-56 cursor-pointer pr-7" +
        (value ? " border-accent/60 text-ink-strong" : " text-ink-soft")
      }
    >
      <option value="">{all}</option>
      {options.map((o) => {
        const [v, text] = typeof o === "string" ? [o, o] : o;
        return (
          <option key={v} value={v}>
            {text}
          </option>
        );
      })}
    </select>
  );
}

/** Narrows a list to one repository; empty means all of them. */
export function RepoFilter({
  repos,
  value,
  onChange,
}: {
  repos: string[];
  value: string;
  onChange: (repo: string) => void;
}) {
  return (
    <Filter
      label="Repository"
      all="All repositories"
      options={repos}
      value={value}
      onChange={onChange}
    />
  );
}
