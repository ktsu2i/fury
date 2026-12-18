import { useEffect } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { keys } from "./api";

/**
 * Listens to /api/events. The server sends "change" whenever the database
 * changes (from the Web UI, the CLI or an Agent); every query is refetched.
 */
export function useLiveUpdates() {
  const qc = useQueryClient();
  useEffect(() => {
    const es = new EventSource("/api/events");
    let timer: ReturnType<typeof setTimeout> | undefined;
    es.addEventListener("change", () => {
      clearTimeout(timer);
      timer = setTimeout(() => void qc.invalidateQueries({ queryKey: keys.all }), 80);
    });
    // After a reconnect, anything may have changed.
    es.addEventListener("hello", () => void qc.invalidateQueries({ queryKey: keys.all }));
    return () => {
      clearTimeout(timer);
      es.close();
    };
  }, [qc]);
}
