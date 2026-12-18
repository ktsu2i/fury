import type * as config from "../api/config.gen";
import type * as server from "../api/server.gen";
import type * as service from "../api/types.gen";

export type Task = service.Task;
export type PullRequest = service.PullRequest;
export type Sidebar = server.Sidebar;
export type RepoConfig = server.RepoConfig;
export type LabelGroup = config.LabelGroup;

export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message);
  }
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(path, {
    method,
    headers: body === undefined ? undefined : { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!res.ok) {
    let msg = res.statusText;
    try {
      msg = ((await res.json()) as { error?: string }).error ?? msg;
    } catch {
      // not JSON
    }
    throw new ApiError(msg, res.status);
  }
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

const qs = (params: Record<string, string | undefined>) => {
  const p = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) if (v) p.set(k, v);
  const s = p.toString();
  return s ? `?${s}` : "";
};

export const api = {
  sidebar: (repo?: string) => request<Sidebar>("GET", `/api/sidebar${qs({ repo })}`),
  config: (repo?: string) => request<RepoConfig>("GET", `/api/config${qs({ repo })}`),
  tasks: (p: { repo?: string; q?: string; sort?: string }) => request<Task[]>("GET", `/api/tasks${qs(p)}`),
  task: (id: string) => request<Task>("GET", `/api/tasks/${id}`),
  updateTask: (id: string, body: server.UpdateTaskRequest) => request<Task>("PATCH", `/api/tasks/${id}`, body),
  checklist: (id: string, body: server.ChecklistRequest) => request<Task>("POST", `/api/tasks/${id}/checklist`, body),
  approve: (ids: string[]) => request<Task[]>("POST", "/api/tasks/approve", { ids }),
  dismiss: (ids: string[], note = "") => request<Task[]>("POST", "/api/tasks/dismiss", { ids, note }),
  requeue: (ids: string[]) => request<Task[]>("POST", "/api/tasks/requeue", { ids }),
  seen: (ids: string[], seen = true) => request<void>("POST", "/api/tasks/seen", { ids, seen }),
  undo: () => request<service.UndoResult>("POST", "/api/undo"),
  prs: (repo?: string) => request<PullRequest[]>("GET", `/api/prs${qs({ repo })}`),
  sync: (repo?: string) => request<service.SyncResult[]>("POST", "/api/prs/sync", { repo: repo ?? "" }),
};

/** Query keys. Every key starts with "fury" so one invalidation refreshes all. */
export const keys = {
  all: ["fury"] as const,
  sidebar: (repo?: string) => ["fury", "sidebar", repo ?? ""] as const,
  config: (repo?: string) => ["fury", "config", repo ?? ""] as const,
  tasks: (p: { repo?: string; q?: string; sort?: string }) => ["fury", "tasks", p] as const,
  task: (id: string) => ["fury", "task", id] as const,
  prs: (repo?: string) => ["fury", "prs", repo ?? ""] as const,
};
