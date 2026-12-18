import { useEffect, useState } from "react";
import { Chip } from "../../components/ui";

const HELP =
  "repo:blog status:inbox,todo priority:high type:bug created:7d is:unseen is:updated is:stalled -type:deps \"phrase\"";

function hasTerm(q: string, term: string) {
  return q.split(/\s+/).includes(term);
}

function toggleTerm(q: string, term: string) {
  const parts = q.split(/\s+/).filter(Boolean);
  return (hasTerm(q, term) ? parts.filter((p) => p !== term) : [...parts, term]).join(" ");
}

/** The query input. Enter applies, Escape restores the applied query. */
export function QueryBar({ value, defaultQuery, onSubmit }: { value: string; defaultQuery: string; onSubmit: (q: string) => void }) {
  const [text, setText] = useState(value);
  useEffect(() => setText(value), [value]);
  const unseen = hasTerm(value, "is:unseen");
  return (
    <div className="flex h-11 flex-none items-center gap-2.5 border-b border-line px-5">
      <label htmlFor="query" className="text-xs whitespace-nowrap text-mute">
        Query
      </label>
      <input
        id="query"
        value={text}
        title={HELP}
        spellCheck={false}
        autoComplete="off"
        onChange={(e) => setText(e.target.value)}
        onKeyDown={(e) => {
          if (e.nativeEvent.isComposing) return;
          if (e.key === "Enter") {
            onSubmit(text.trim() || defaultQuery);
            e.currentTarget.blur();
          } else if (e.key === "Escape") {
            setText(value);
            e.currentTarget.blur();
          }
        }}
        className="h-7 min-w-0 flex-1 rounded-md border border-edge-soft bg-panel px-2.5 font-mono text-[12.5px] text-ink focus:outline-none focus-visible:outline-2"
      />
      <button type="button" className="cursor-pointer border-0 bg-transparent p-0" aria-pressed={unseen} onClick={() => onSubmit(toggleTerm(value, "is:unseen"))}>
        <Chip color={unseen ? "#E4E4E7" : undefined} border={unseen ? "#3F3F46" : undefined}>
          Unseen
        </Chip>
      </button>
    </div>
  );
}
