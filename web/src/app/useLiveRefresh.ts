import { useEffect } from "react";
import { useQueryClient } from "@tanstack/react-query";

export function useLiveRefresh() {
  const client = useQueryClient();
  useEffect(() => {
    const events = new EventSource("/api/events");
    // A write refetches every query once its files are saved, so the change
    // events it causes would only cancel that refetch and start it again.
    const refresh = () => {
      if (!client.isMutating()) void client.invalidateQueries();
    };
    events.addEventListener("hello", refresh);
    events.addEventListener("change", refresh);
    return () => events.close();
  }, [client]);
}
