import { useRef } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { request, type Write } from "../lib/api";

/**
 * Sends changes to the server one at a time, and reads everything again once
 * each has settled. A write asked for while one is under way is dropped.
 */
export function useWrite() {
  const client = useQueryClient();
  const writing = useRef(false);
  const mutation = useMutation({
    mutationFn: ({ path, data }: { path: string; data: object }) =>
      request(path, data),
    onSettled: async () => {
      try {
        await client.invalidateQueries();
      } finally {
        writing.current = false;
      }
    },
  });
  const write: Write = (path, data, done) => {
    if (writing.current) return;
    writing.current = true;
    mutation.mutate({ path, data }, { onSuccess: () => done?.() });
  };
  return {
    write,
    busy: mutation.isPending,
    error: mutation.error,
    /** Forgets the last write's error. */
    reset: mutation.reset,
  };
}
