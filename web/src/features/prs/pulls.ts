import { useData } from "../../lib/api";

export type PR = {
  repo: string;
  number: number;
  title: string;
  body: string;
  url: string;
  group: string;
  ci: string;
  review: string;
  mergeable: string;
  created_at: string;
  updated_at: string;
};

const interval = 3 * 60_000;

// The server fetches the PRs of `opened` too, in case fury.yaml does not
// list it.
export function usePulls(opened: string, enabled = true) {
  return useData<PR[]>(
    "prs" + (opened ? "?" + new URLSearchParams({ repo: opened }) : ""),
    enabled,
    interval,
  );
}
