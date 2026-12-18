import { tint } from "../../lib/color";
import { title } from "../../lib/format";
import { css } from "../../ui/css";
import { statuses } from "./tasks";

/**
 * Each status has its own color and shape, so it reads at a glance and
 * without color too: Inbox dashed, Todo hollow, In Progress half, In Review
 * three quarters, Done checked, Dismissed crossed.
 */
export const statusColor: Record<string, string> = {
  inbox: "#a78bfa",
  todo: "#d4d6da",
  in_progress: "#f5a524",
  in_review: "#3e9bf2",
  done: "#3fb950",
  // GitHub's red for closed issues and PRs.
  dismissed: "#f85149",
};

/** Inline colors for something that shows a status: text, border, fill. */
export function statusTone(status: string) {
  const color = statusColor[status] ?? "#8a8f98";
  return { color, borderColor: tint(color, 45), backgroundColor: tint(color, 12) };
}

export function StatusMark({ status, size = 12 }: { status: string; size?: number }) {
  const color = statusColor[status] ?? "#8a8f98";
  const filled = status === "done" || status === "dismissed";
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 12 12"
      aria-hidden="true"
      className="flex-none"
    >
      <circle
        cx="6"
        cy="6"
        r="4.75"
        fill={filled ? color : "none"}
        stroke={color}
        strokeWidth="1.5"
        strokeDasharray={status === "inbox" ? "2 1.6" : undefined}
      />
      {status === "in_progress" && (
        <path d="M6 2.75a3.25 3.25 0 0 1 0 6.5z" fill={color} />
      )}
      {status === "in_review" && (
        <path d="M6 6V2.75A3.25 3.25 0 1 1 2.75 6z" fill={color} />
      )}
      {status === "done" && (
        <path
          d="M3.8 6.1l1.5 1.5 2.9-3"
          fill="none"
          stroke="var(--color-bg)"
          strokeWidth="1.4"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      )}
      {status === "dismissed" && (
        <path
          d="M4.3 4.3l3.4 3.4M7.7 4.3L4.3 7.7"
          stroke="var(--color-bg)"
          strokeWidth="1.4"
          strokeLinecap="round"
        />
      )}
    </svg>
  );
}

/** Sets the status of a task, or of every selected one when it has none. */
export function StatusSelect({
  value,
  onChange,
}: {
  value?: string;
  onChange: (status: string) => void;
}) {
  return (
    <select
      aria-label="Set status"
      className={css.select + " font-medium"}
      style={value ? statusTone(value) : undefined}
      value={value ?? ""}
      onChange={(e) => onChange(e.target.value)}
    >
      {!value && (
        <option value="" disabled>
          Set status…
        </option>
      )}
      {statuses.map((s) => (
        <option key={s} value={s}>
          {title(s)}
        </option>
      ))}
    </select>
  );
}
