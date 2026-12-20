import { css } from "./css";
import { Icon, icons } from "./Icon";
import { Kbd } from "./Kbd";

export function DetailsToggle({ open, onToggle }: { open: boolean; onToggle: () => void }) {
  const label = open ? "Hide details" : "Show details";
  return (
    <button
      type="button"
      aria-label={label}
      title={label + " (Space)"}
      aria-pressed={open}
      onClick={onToggle}
      className={css.btn + " " + css.quiet + " h-7 gap-1.5 px-2"}
    >
      <Icon d={icons.panel} />
      <Kbd>Space</Kbd>
    </button>
  );
}
