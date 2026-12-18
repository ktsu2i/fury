import { useState } from "react";
import { hue } from "../../lib/color";
import { Chip } from "../../ui/Chip";
import type { Config } from "../config/config";

const named: Record<string, string> = {
  bug: "#e5484d",
  test: "#3e9bf2",
  refactor: "#a78bfa",
  perf: "#f5a524",
  feature: "#3fb950",
  docs: "#2dd4bf",
  deps: "#8a8f98",
  security: "#ec4899",
};

export const labelColor = (label: string) => named[label.split(":").at(-1)!] ?? hue(label);

export const LabelChip = ({ label }: { label: string }) => (
  <Chip color={labelColor(label)}>{label}</Chip>
);

/** Every label fury.yaml offers, each pressed when the task has it. */
export function LabelToggles({
  cfg,
  labels,
  onToggle,
}: {
  cfg: Config;
  labels: string[];
  onToggle: (name: string, active: boolean, single: boolean) => void;
}) {
  return (
    <div className="flex flex-wrap gap-1.5">
      {cfg.labels?.map((g) =>
        g.values.map((v) => {
          const name = g.name + ":" + v.name;
          const active = labels.includes(name);
          return (
            <button
              type="button"
              key={name}
              aria-pressed={active}
              title={v.description}
              onClick={() => onToggle(name, active, g.single)}
              className="inline-flex h-[22px] cursor-pointer items-center gap-[5px] rounded-full border border-dashed border-edge bg-transparent px-2 text-[11.5px] whitespace-nowrap text-mute hover:text-ink-soft aria-pressed:border-solid aria-pressed:border-edge-soft aria-pressed:text-ink-soft"
            >
              <span
                aria-hidden="true"
                className="size-1.5 rounded-full"
                style={{ background: active ? labelColor(name) : "#3a3c42" }}
              />
              {name}
            </button>
          );
        }),
      )}
    </div>
  );
}

/**
 * The detail pane's labels: only the task's own, each removable, with the
 * full list a click away for adding or switching.
 */
export function LabelPicker({
  cfg,
  labels,
  onToggle,
}: {
  cfg: Config;
  labels: string[];
  onToggle: (name: string, active: boolean) => void;
}) {
  const [editing, setEditing] = useState(false);
  const small =
    "inline-flex h-[22px] cursor-pointer items-center gap-1 rounded-full border border-edge-soft bg-transparent px-2 text-[11.5px] whitespace-nowrap text-mute hover:text-ink";
  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap items-center gap-1.5">
        {labels.map((l) => (
          <span
            key={l}
            className="inline-flex h-[22px] items-center gap-[5px] rounded-full border border-edge-soft pr-1 pl-2 text-[11.5px] whitespace-nowrap text-ink-soft"
          >
            <span
              aria-hidden="true"
              className="size-1.5 rounded-full"
              style={{ background: labelColor(l) }}
            />
            {l}
            <button
              type="button"
              aria-label={"Remove " + l}
              onClick={() => onToggle(l, true)}
              className="flex size-4 cursor-pointer items-center justify-center rounded-full border-0 bg-transparent p-0 text-mute hover:bg-raised hover:text-ink"
            >
              <svg
                width="8"
                height="8"
                viewBox="0 0 8 8"
                stroke="currentColor"
                strokeWidth="1.4"
                strokeLinecap="round"
                aria-hidden="true"
              >
                <path d="M1.5 1.5l5 5M6.5 1.5l-5 5" />
              </svg>
            </button>
          </span>
        ))}
        {!labels.length && !editing && <span className="text-[13px] text-mute">No labels</span>}
        <button
          type="button"
          aria-expanded={editing}
          onClick={() => setEditing(!editing)}
          className={small}
        >
          {editing ? "Done" : "Edit labels"}
        </button>
      </div>
      {editing && (
        <div className="rounded-lg border border-line bg-panel p-2">
          <LabelToggles cfg={cfg} labels={labels} onToggle={onToggle} />
        </div>
      )}
    </div>
  );
}
