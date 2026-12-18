import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/inbox")({
  component: () => <div className="p-5 text-mute">inbox</div>,
});
