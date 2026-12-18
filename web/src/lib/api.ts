import { useQuery } from "@tanstack/react-query";

/** Sends a change to the server; `done` runs once it has succeeded. */
export type Write = (path: string, data: object, done?: () => void) => void;

export async function request<T>(path: string, data?: object): Promise<T> {
  const response = await fetch(
    "/api/" + path,
    data
      ? {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(data),
        }
      : undefined,
  );
  // Errors from the server's own checks (host, origin) are plain text.
  const text = await response.text();
  let result;
  try {
    result = JSON.parse(text);
  } catch {
    throw new Error(text.trim() || response.statusText);
  }
  if (!response.ok) throw new Error(result.error);
  return result;
}

/** Reads `/api/<path>`, cached under the path. */
export function useData<T>(path: string, enabled = true, every?: number) {
  return useQuery({
    queryKey: [path],
    queryFn: () => request<T>(path),
    enabled,
    retry: false,
    refetchInterval: every,
  });
}
