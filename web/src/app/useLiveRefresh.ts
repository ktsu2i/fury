import { useEffect } from "react";
import { useQueryClient } from "@tanstack/react-query";

export function useLiveRefresh() {
  const client = useQueryClient();
  useEffect(() => {
    const events = new EventSource("/api/events");
    const refresh = () => {
      void client.invalidateQueries();
    };
    events.addEventListener("hello", refresh);
    events.addEventListener("change", refresh);
    return () => events.close();
  }, [client]);
}
