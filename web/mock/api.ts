import type { IncomingMessage, ServerResponse } from "node:http";
import type { Plugin } from "vite";
import type { FullTask as Task } from "../src/features/tasks/tasks";
import { config, prs, tasks } from "./data.ts";

type Edit = {
  ids?: string[];
  revisions?: Record<string, string>;
  title?: string;
  body?: string;
  status?: string;
  priority?: string;
  note?: string;
  add?: string[];
  remove?: string[];
  checklist?: { line: number; checked: boolean };
  repo?: string;
};

// Like fury, answer a mistake in the request with 422 and a change made since with 409.
class ApiError extends Error {
  constructor(
    readonly status: number,
    error: string,
  ) {
    super(error);
  }
}

const statuses = new Set(["inbox", "todo", "in_progress", "in_review", "done", "dismissed"]);
const closed = (t: Task) => t.status === "done" || t.status === "dismissed";
const sameRepo = (a: string, b: string) => a.toLowerCase() === b.toLowerCase();
const status = (v: string) => {
  const s = v.toLowerCase().replaceAll("-", "_");
  if (!statuses.has(s)) throw new Error(`unknown status "${v}"`);
  return s;
};

function taskId(word: string) {
  const m = /^(?:task-)?0*([1-9]\d*)$/i.exec(word.trim());
  return m ? "TASK-" + m[1] : "";
}

function matcher(query: string) {
  const terms = query.split(/\s+/).filter(Boolean);
  const tests = terms.map((term) => {
    const quoted = /^"(.*)"$/s.exec(term);
    const neg = !quoted && term.startsWith("-");
    const [key = "", rest] = quoted ? [quoted[1]] : term.replace(/^-/, "").split(/:(.*)/s);
    const one = (v: string): ((t: Task) => boolean) => {
      switch (key) {
        case "status":
          return (t) => t.status === status(v);
        case "is":
          return (t) => closed(t) === (v.toLowerCase() === "closed");
        case "id": {
          const id = taskId(v);
          if (!id) throw new Error(`invalid task ID "${v}"`);
          return (t) => t.id === id;
        }
        case "repo":
          return (t) =>
            t.repo.toLowerCase() === v.toLowerCase() ||
            t.repo.toLowerCase().endsWith("/" + v.toLowerCase());
        case "priority":
          return (t) => t.priority === v;
        case "sort":
          return () => true;
        default:
          return (t) => (t.labels ?? []).includes(key + ":" + v);
      }
    };
    const alternatives =
      rest === undefined
        ? [
            (t: Task) =>
              t.id === taskId(key) ||
              (t.title + "\n" + t.body + "\n" + t.notes).toLowerCase().includes(key.toLowerCase()),
          ]
        : rest.split(",").map(one);
    return (t: Task) => alternatives.some((a) => a(t)) !== neg;
  });
  // As in fury, -status: and -id: only narrow the open tasks; -is:open asks for closed ones.
  const byStatus = terms.some((t) => /^(-?is|status|id):/.test(t));
  return (t: Task) => (byStatus || !closed(t)) && tests.every((f) => f(t));
}

function message(err: unknown) {
  return err instanceof Error ? err.message : String(err);
}

function setChecklist(body: string, line: number, checked: boolean) {
  const lines = body.split("\n");
  const item = /^((?:\s*>)*\s*(?:[-*+]|\d{1,9}[.)])\s+\[)[ xX](\]\s.*)$/s.exec(
    lines[line - 1] ?? "",
  );
  if (!item) throw new Error(`line ${line} is not a checklist item`);
  lines[line - 1] = item[1] + (checked ? "x" : " ") + item[2];
  return lines.join("\n");
}

function label(t: Task, add: string[] = [], remove: string[] = []) {
  let labels = (t.labels ?? []).filter((l) => !remove.includes(l));
  for (const l of add) {
    const [group = "", value] = l.split(":");
    const g = config.labels?.find((x) => x.name === group);
    if (!g || !g.values.some((v) => v.name === value)) throw new Error(`unknown label "${l}"`);
    if (g.single) labels = labels.filter((x) => !x.startsWith(group + ":"));
    if (!labels.includes(l)) labels.push(l);
  }
  return labels;
}

export function mockApi(): Plugin {
  let data = tasks();
  let next = data.length + 1;
  const listeners = new Set<ServerResponse>();
  const changed = () => {
    for (const res of listeners) res.write("event: change\ndata: {}\n\n");
  };
  const touch = (t: Task): Task => ({
    ...t,
    revision: "r" + Math.random().toString(36).slice(2, 8),
    updated_at: new Date().toISOString(),
  });

  function edit(e: Edit) {
    const ids = e.ids ?? [];
    if (!ids.length) throw new Error("missing task ID");
    const many = ids.length > 1;
    if (
      many &&
      (!e.status ||
        e.title !== undefined ||
        e.body !== undefined ||
        e.priority ||
        e.note ||
        e.add?.length ||
        e.remove?.length ||
        e.checklist)
    )
      throw new Error("multiple IDs require a status-only edit");
    // Like fury, repo narrows which tasks the IDs may name; it never moves a task.
    for (const id of ids)
      if (!data.some((t) => t.id === id && (!e.repo || sameRepo(t.repo, e.repo))))
        throw new ApiError(404, `${id} not found`);
    const result: Task[] = [];
    const after = data.map((t) => {
      if (!ids.includes(t.id)) return t;
      const want = e.revisions?.[t.id];
      if (want && want !== t.revision)
        throw new ApiError(409, `${t.id} changed since you opened it`);
      let body = e.body ?? t.body;
      if (e.checklist) body = setChecklist(body, e.checklist.line, e.checklist.checked);
      if (e.priority && !config.priorities.values.includes(e.priority))
        throw new Error(`unknown priority "${e.priority}"`);
      const stamp = new Date().toISOString().slice(0, 16).replace("T", " ");
      const u = touch({
        ...t,
        title: e.title ?? t.title,
        body,
        status: e.status ? status(e.status) : t.status,
        priority: e.priority || t.priority,
        labels: label(t, e.add, e.remove),
        notes: e.note ? t.notes + `### ${stamp}\n${e.note}\n` : t.notes,
      });
      result.push(u);
      return u;
    });
    data = after;
    return result;
  }

  function create(c: Partial<Task> & { labels?: string[] }) {
    if (!c.title?.trim()) throw new Error("title required");
    const st = c.status || "inbox";
    if (st !== "inbox" && st !== "todo") throw new Error("initial status must be inbox or todo");
    const t = touch({
      id: "TASK-" + next++,
      title: c.title,
      body: c.body ?? "",
      notes: "",
      repo: c.repo ?? "",
      status: st,
      priority: c.priority || config.priorities.default,
      labels: [],
      revision: "",
      updated_at: "",
    });
    t.labels = label(t, c.labels ?? []);
    data = [...data, t];
    return t;
  }

  const posts: Record<string, (body: never) => unknown> = {
    create,
    edit,
    refresh: () => ({}),
  };

  async function handle(req: IncomingMessage, res: ServerResponse) {
    const url = new URL(req.url ?? "/", "http://mock");
    const send = (code: number, body: unknown) => {
      res.statusCode = code;
      res.setHeader("Content-Type", "application/json");
      res.end(JSON.stringify(body));
    };
    const route = url.pathname.replace(/^\/api\//, "");
    if (req.method === "GET") {
      switch (route) {
        case "events":
          res.writeHead(200, {
            "Content-Type": "text/event-stream",
            "Cache-Control": "no-cache",
            Connection: "keep-alive",
          });
          res.write("event: hello\ndata: {}\n\n");
          listeners.add(res);
          req.on("close", () => listeners.delete(res));
          return;
        case "config":
          return send(200, config);
        case "tasks": {
          const repo = url.searchParams.get("repo");
          try {
            const match = matcher(url.searchParams.get("q") ?? "");
            return send(200, {
              tasks: data
                .filter((t) => (!repo || sameRepo(t.repo, repo)) && match(t))
                .map((t) =>
                  Object.fromEntries(
                    Object.entries(t).filter(([k]) => k !== "body" && k !== "notes"),
                  ),
                ),
              warnings: [],
            });
          } catch (err) {
            return send(400, { error: message(err) });
          }
        }
        case "counts": {
          const counts: Record<string, Record<string, number>> = {};
          for (const t of data) {
            const byStatus = (counts[t.repo] ??= {});
            byStatus[t.status] = (byStatus[t.status] ?? 0) + 1;
          }
          return send(200, counts);
        }
        case "prs": {
          const repo = url.searchParams.get("repo");
          return send(
            200,
            prs().filter((p) => !repo || p.repo === repo),
          );
        }
      }
    }
    const one = req.method === "GET" && /^tasks\/(.+)$/.exec(route);
    if (one) {
      const t = data.find((x) => x.id === decodeURIComponent(one[1]!));
      return t ? send(200, t) : send(404, { error: `${one[1]} not found` });
    }
    const action = posts[route];
    if (req.method !== "POST" || !action) return send(404, { error: "not found" });
    let raw = "";
    for await (const chunk of req) raw += chunk;
    try {
      // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- the mock trusts the Web UI's request bodies.
      const out = action(JSON.parse(raw || "{}") as never);
      send(200, out);
    } catch (err) {
      send(err instanceof ApiError ? err.status : 422, { error: message(err) });
    }
    changed();
  }

  return {
    name: "fury-mock-api",
    configureServer(server) {
      server.middlewares.use("/api", (req, res) => {
        // Connect strips the /api prefix; put it back for one route table.
        req.url = "/api" + (req.url ?? "");
        void handle(req, res);
      });
    },
  };
}
