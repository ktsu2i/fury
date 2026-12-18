import { createRootRoute, Outlet } from "@tanstack/react-router";
import { useCallback } from "react";
import { Sidebar } from "../components/Sidebar";
import { Toaster } from "../components/Toast";
import { useKeys } from "../lib/keyboard";
import { useLiveUpdates } from "../lib/sse";

export type RootSearch = { repo?: string };

export const Route = createRootRoute({
  validateSearch: (s: Record<string, unknown>): RootSearch => ({
    repo: typeof s.repo === "string" && s.repo ? s.repo : undefined,
  }),
  component: Root,
});

function Root() {
  useLiveUpdates();
  const focusSearch = useCallback(() => {
    document.getElementById("query")?.focus();
  }, []);
  useKeys({ "/": focusSearch });
  return (
    <div className="flex h-full min-h-0">
      <Sidebar onSearch={focusSearch} />
      <main className="flex min-w-0 flex-1">
        <Outlet />
      </main>
      <Toaster />
    </div>
  );
}
