export const readable = (s: string) => s.replaceAll("_", " ");
export const title = (s: string) =>
  readable(s).replace(/\b\w/g, (c) => c.toUpperCase());
export const short = (repo: string) => repo.split("/").at(-1)!;

const units: [Intl.RelativeTimeFormatUnit, number][] = [
  ["day", 86400],
  ["hour", 3600],
  ["minute", 60],
];
/** "5 min. ago", "yesterday"; empty when the time is unknown. */
export function ago(time: string | undefined, now = Date.now()) {
  const seconds = (new Date(time ?? "").getTime() - now) / 1000;
  if (Number.isNaN(seconds)) return "";
  const format = new Intl.RelativeTimeFormat("en", {
    numeric: "auto",
    style: "short",
  });
  for (const [unit, size] of units)
    if (Math.abs(seconds) >= size)
      return format.format(Math.round(seconds / size), unit);
  return "just now";
}
/** The Inbox's date groups: Today, Yesterday, This week, Earlier. */
export function day(time: string | undefined, now = new Date()) {
  const start = new Date(now).setHours(0, 0, 0, 0);
  const t = new Date(time ?? "").getTime();
  if (t >= start) return "Today";
  if (t >= start - 86400e3) return "Yesterday";
  if (t >= start - 6 * 86400e3) return "This week";
  return "Earlier";
}
