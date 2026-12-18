import { vi } from "vitest";
import type { PullRequest, RepoConfig, Sidebar, Task } from "../lib/api";

/** A stand-in for the browser's EventSource; tests fire server events with emit. */
export class FakeEventSource {
  static instances: FakeEventSource[] = [];
  closed = false;
  private listeners = new Map<string, Set<() => void>>();
  constructor(readonly url: string) {
    FakeEventSource.instances.push(this);
  }
  addEventListener(type: string, fn: () => void) {
    if (!this.listeners.has(type)) this.listeners.set(type, new Set());
    this.listeners.get(type)!.add(fn);
  }
  close() {
    this.closed = true;
  }
  emit(type: string) {
    this.listeners.get(type)?.forEach((fn) => fn());
  }
}

const iso = (minutesAgo: number) => new Date(Date.now() - minutesAgo * 60_000).toISOString();

export function task(n: number, o: Partial<Task> = {}): Task {
  return {
    id: `TASK-${n}`,
    number: n,
    repository: "acme/blog",
    repository_id: 1,
    title: `Task ${n}`,
    body: "",
    status: "inbox",
    priority: "medium",
    labels: [],
    unseen: false,
    updated: false,
    created_at: iso(n),
    updated_at: iso(n),
    ...o,
  };
}

export function pr(n: number, o: Partial<PullRequest> = {}): PullRequest {
  return {
    id: n,
    repository: "acme/blog",
    number: n,
    title: `PR ${n}`,
    url: `https://github.com/acme/blog/pull/${n}`,
    author: "octo",
    head_ref: `fix-${n}`,
    state: "open",
    draft: false,
    ci_state: "success",
    review_requested: false,
    mergeable: "mergeable",
    additions: 10,
    deletions: 2,
    group: "ready_to_merge",
    group_label: "Ready to merge",
    tasks: [],
    created_at: iso(n),
    updated_at: iso(n),
    synced_at: iso(1),
    ...o,
  };
}

export function sidebar(o: Partial<Sidebar> = {}): Sidebar {
  return {
    repositories: [],
    inbox: 0,
    unseen: 0,
    prs: 0,
    views: [],
    last_synced_at: "",
    syncing: false,
    address: "127.0.0.1:4747",
    ...o,
  };
}

export const config: RepoConfig = {
  labels: [{ name: "type", single: true, values: [{ name: "bug" }, { name: "docs" }] }],
  priorities: { values: ["high", "medium", "low"], default: "medium" },
  views: [],
};

export type Call = { method: string; path: string; search: URLSearchParams; body: unknown; params: Record<string, string> };
type Handler = (c: Call) => unknown;

/** Filters tasks the way the tests need: status:a,b and is:closed. */
function filterTasks(tasks: Task[], q: string): Task[] {
  if (q.includes("is:closed")) return tasks.filter((t) => t.status === "done" || t.status === "dismissed");
  const m = /status:([\w,-]+)/.exec(q);
  if (!m) return tasks;
  const want = m[1]!.split(",");
  return tasks.filter((t) => want.includes(t.status));
}

function match(pattern: string, path: string): Record<string, string> | null {
  const a = pattern.split("/");
  const b = path.split("/");
  if (a.length !== b.length) return null;
  const params: Record<string, string> = {};
  for (let i = 0; i < a.length; i++) {
    if (a[i]!.startsWith(":")) params[a[i]!.slice(1)] = decodeURIComponent(b[i]!);
    else if (a[i] !== b[i]) return null;
  }
  return params;
}

/**
 * Replaces fetch with an in-memory fury API. Handlers return a value (sent as
 * JSON), undefined (204) or a Response. Every request is recorded in calls.
 */
export function fakeApi(db: { tasks?: Task[]; prs?: PullRequest[]; sidebar?: Sidebar; config?: RepoConfig } = {}, overrides: Record<string, Handler> = {}) {
  const tasks = db.tasks ?? [];
  const routes: Record<string, Handler> = {
    "GET /api/sidebar": () => db.sidebar ?? sidebar(),
    "GET /api/config": () => db.config ?? config,
    "GET /api/tasks": (c) => filterTasks(tasks, c.search.get("q") ?? ""),
    "GET /api/tasks/:id": (c) => tasks.find((t) => t.id === c.params.id) ?? Response.json({ error: "task not found" }, { status: 404 }),
    "PATCH /api/tasks/:id": (c) => tasks.find((t) => t.id === c.params.id),
    "POST /api/tasks/:id/checklist": (c) => tasks.find((t) => t.id === c.params.id),
    "POST /api/tasks/approve": (c) => tasks.filter((t) => (c.body as { ids: string[] }).ids.includes(t.id)),
    "POST /api/tasks/dismiss": (c) => tasks.filter((t) => (c.body as { ids: string[] }).ids.includes(t.id)),
    "POST /api/tasks/requeue": (c) => tasks.filter((t) => (c.body as { ids: string[] }).ids.includes(t.id)),
    "POST /api/tasks/seen": () => undefined,
    "POST /api/undo": () => ({ tasks: [] }),
    "GET /api/prs": () => db.prs ?? [],
    "POST /api/prs/sync": () => [],
    ...overrides,
  };
  const calls: Call[] = [];
  const fetch = vi.fn(async (input: string, init: RequestInit = {}) => {
    const url = new URL(input, "http://localhost");
    const method = init.method ?? "GET";
    const body = typeof init.body === "string" ? JSON.parse(init.body) : undefined;
    for (const [key, handler] of Object.entries(routes)) {
      const [m, pattern] = key.split(" ") as [string, string];
      const params = m === method ? match(pattern, url.pathname) : null;
      if (!params) continue;
      const call = { method, path: url.pathname, search: url.searchParams, body, params };
      calls.push(call);
      const out = await handler(call);
      if (out instanceof Response) return out;
      return out === undefined ? new Response(null, { status: 204 }) : Response.json(out);
    }
    throw new Error(`unexpected request ${method} ${url.pathname}`);
  });
  vi.stubGlobal("fetch", fetch);
  return { calls, fetch, tasks, called: (key: string) => calls.filter((c) => `${c.method} ${c.path}` === key) };
}
