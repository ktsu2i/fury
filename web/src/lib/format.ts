/** "10m ago", "yesterday", "3d ago"… for a stored UTC time. */
export function ago(iso: string, now = Date.now()): string {
  if (!iso) return "";
  const t = Date.parse(iso);
  if (Number.isNaN(t)) return "";
  const s = Math.max(0, Math.round((now - t) / 1000));
  if (s < 60) return "now";
  const m = Math.round(s / 60);
  if (m < 60) return `${m}m ago`;
  const h = Math.round(m / 60);
  const today = new Date(now);
  today.setHours(0, 0, 0, 0);
  if (t >= today.getTime()) return `${h}h ago`;
  if (t >= today.getTime() - 86_400_000) return "yesterday";
  const d = Math.ceil((today.getTime() - t) / 86_400_000);
  if (d < 30) return `${d}d ago`;
  const dt = new Date(t);
  return `${dt.getFullYear()}/${dt.getMonth() + 1}/${dt.getDate()}`;
}

export type DateGroup = "Today" | "Yesterday" | "This week" | "Older";

/** Buckets a time for the list group headers. */
export function dateGroup(iso: string, now = Date.now()): DateGroup {
  const t = Date.parse(iso);
  const today = new Date(now);
  today.setHours(0, 0, 0, 0);
  const start = today.getTime();
  if (t >= start) return "Today";
  if (t >= start - 86_400_000) return "Yesterday";
  if (t >= start - 6 * 86_400_000) return "This week";
  return "Older";
}

const palette = ["#3E9BF2", "#E4E4E7", "#A78BFA", "#2DD4BF", "#F5A524", "#EC4899", "#3FB950"];

/** A stable color for a repository name. */
export function repoColor(name: string): string {
  let h = 0;
  for (const c of name) h = (h * 31 + c.charCodeAt(0)) >>> 0;
  return palette[h % palette.length]!;
}

const labelColors: Record<string, string> = {
  bug: "#E5484D",
  test: "#3E9BF2",
  refactor: "#A78BFA",
  perf: "#F5A524",
  deps: "#8A8F98",
  security: "#EC4899",
  feature: "#3FB950",
  docs: "#B4B8BF",
};

/** Color of a label dot: known type values have fixed colors, other groups a hashed one. */
export function labelColor(label: string): string {
  const [group = "", value = ""] = label.split(":");
  if (group === "type" && labelColors[value]) return labelColors[value]!;
  return group === "type" ? "#8A8F98" : repoColor(group);
}

/** The short repository name shown in rows (owner/name → name). */
export const shortRepo = (full: string) => full.slice(full.lastIndexOf("/") + 1);

/** Local date and time, "12/18 14:05". */
export function clock(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  const p = (n: number) => String(n).padStart(2, "0");
  return `${d.getMonth() + 1}/${d.getDate()} ${p(d.getHours())}:${p(d.getMinutes())}`;
}
