import { css } from "./css";

export function Filter({
  label,
  all,
  options,
  value,
  onChange,
}: {
  label: string;
  all: string;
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
