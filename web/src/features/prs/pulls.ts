import { useData } from "../../lib/api";

export type PR = {
  repo: string;
  number: number;
  title: string;
  url: string;
  group: string;
  ci: string;
  review: string;
  mergeable: string;
};

/** How often an open PR page asks for PRs again (the server asks GitHub). */
const interval = 3 * 60_000;

/**
 * Open PRs. `opened` is the repository the page was opened on: the server
 * fetches its PRs along with fury.yaml's, in case fury.yaml does not list it.
 */
export function usePulls(opened: string, enabled = true) {
  return useData<PR[]>(
    "prs" + (opened ? "?" + new URLSearchParams({ repo: opened }) : ""),
    enabled,
    interval,
  );
}
