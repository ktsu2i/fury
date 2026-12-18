import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/prs")({
  component: () => <div className="p-5 text-mute">prs</div>,
});
