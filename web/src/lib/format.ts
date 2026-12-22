export const readable = (s: string) => s.replaceAll("_", " ");
export const title = (s: string) => readable(s).replace(/\b\w/g, (c) => c.toUpperCase());
export const short = (repo: string) => repo.split("/").at(-1)!;
// Sized to the longest name shown, so short names leave no gap before the
// title; past the cap a name wraps rather than push every title right.
export const repoWidth = (repos: string[]) =>
  Math.min(Math.max(0, ...repos.map((r) => short(r).length)), 12) + "ch";

const units: [Intl.RelativeTimeFormatUnit, number][] = [
  ["day", 86400],
  ["hour", 3600],
  ["minute", 60],
];
// Building a formatter is slow enough to notice when every row of a long list
// does it.
const relative = new Intl.RelativeTimeFormat("en", { numeric: "auto", style: "short" });
export function ago(time: string | undefined, now = Date.now()) {
  const seconds = (new Date(time ?? "").getTime() - now) / 1000;
  if (Number.isNaN(seconds)) return "";
  for (const [unit, size] of units)
    if (Math.abs(seconds) >= size) return relative.format(Math.round(seconds / size), unit);
  return "just now";
}
export function day(time: string | undefined, now = new Date()) {
  const start = new Date(now).setHours(0, 0, 0, 0);
  const t = new Date(time ?? "").getTime();
  if (t >= start) return "Today";
  if (t >= start - 86400e3) return "Yesterday";
  if (t >= start - 6 * 86400e3) return "This week";
  return "Earlier";
}
