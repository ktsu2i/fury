import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/tasks")({
  component: () => <div className="p-5 text-mute">tasks</div>,
});
