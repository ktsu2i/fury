import { createFileRoute } from "@tanstack/react-router";

type Search = { repo?: string; sel?: string };

export const Route = createFileRoute("/tasks")({
  validateSearch: (s: Record<string, unknown>): Search => ({
    repo: typeof s.repo === "string" && s.repo ? s.repo : undefined,
    sel: typeof s.sel === "string" && s.sel ? s.sel : undefined,
  }),
  component: () => <div className="p-5 text-mute">tasks</div>,
});
