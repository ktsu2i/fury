export type Task = {
  id: string;
  title: string;
  body: string;
  notes: string;
  repo: string;
  status: string;
  priority: string;
  labels: string[] | null;
  revision: string;
  updated_at: string;
};
export type Config = {
  repos: string[];
  priorities: { values: string[]; default: string };
  labels:
    | {
        name: string;
        single: boolean;
        values: { name: string; description?: string }[];
      }[]
    | null;
  views: { name: string; query: string }[] | null;
};
export type PR = {
  repo: string;
  number: number;
  title: string;
  url: string;
  group: string;
  ci: string;
  review: string;
  mergeable: string;
};
export type Write = (path: string, data: object, done?: () => void) => void;
export const statuses = [
  "inbox",
  "todo",
  "in_progress",
  "in_review",
  "done",
  "dismissed",
];
export const readable = (s: string) => s.replaceAll("_", " ");
export async function request<T>(path: string, data?: object): Promise<T> {
  const response = await fetch(
    "/api/" + path,
    data
      ? {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(data),
        }
      : undefined,
  );
  // Errors from the server's own checks (host, origin) are plain text.
  const text = await response.text();
  let result;
  try {
    result = JSON.parse(text);
  } catch {
    throw new Error(text.trim() || response.statusText);
  }
  if (!response.ok) throw new Error(result.error);
  return result;
}
export function patch(tasks: Task[], fields: object) {
  return {
    ids: tasks.map((t) => t.id),
    revisions: Object.fromEntries(tasks.map((t) => [t.id, t.revision])),
    ...fields,
  };
}
