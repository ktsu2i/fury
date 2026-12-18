import { type ReactNode, useState } from "react";
import { hue } from "../../lib/color";
import { readable, short, title } from "../../lib/format";
import { Alert } from "../../ui/Alert";
import { Band } from "../../ui/Band";
import { Chip, Dot } from "../../ui/Chip";
import { css } from "../../ui/css";
import { Icon, icons } from "../../ui/Icon";
import { usePulls } from "./pulls";

const groups: Record<string, [string, string]> = {
  ready_to_merge: ["Ready to merge", "#3fb950"],
  needs_my_review: ["Needs my review", "#3e9bf2"],
  needs_fixes: ["Needs fixes", "#f5a524"],
  waiting_for_ci: ["Waiting for CI", "#8a8f98"],
  // GitHub's purple for merged PRs: these are on their way.
  queued_to_merge: ["Queued to merge", "#a371f7"],
  draft: ["Draft", "#5b5f66"],
};
const group = (g: string) => groups[g] ?? [title(g), hue(g)];
/** Groups in this order; any the server adds later go last. */
const order = Object.keys(groups);
const rank = (g: string) =>
  order.includes(g) ? order.indexOf(g) : order.length;

const checks: Record<string, [string, string, string]> = {
  success: ["#3fb950", icons.ok, "CI passed"],
  failure: ["#e5484d", icons.fail, "CI failed"],
  pending: ["#f5a524", icons.running, "CI running"],
};
function CI({ state }: { state: string }) {
  const [color, d, label] = checks[state] ?? ["#8a8f98", icons.none, "No CI"];
  return (
    <svg
      width="14"
      height="14"
      viewBox="0 0 16 16"
      fill="none"
      stroke={color}
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      role="img"
      aria-label={label}
      className="flex-none"
    >
      <path d={d} />
    </svg>
  );
}

/** Open pull requests, fetched from GitHub by the server. */
export function PullRequestsPage({
  opened,
  repo,
  search,
  repoFilter,
  refresh,
  busy,
  editing,
  error,
}: {
  /** The repository the page was opened on; see usePulls. */
  opened: string;
  repo: string;
  /** Plain words from the sidebar's search box, looked for in titles. */
  search: string;
  /** The repository filter, shown above the list. */
  repoFilter: ReactNode;
  refresh: () => void;
  /** A write is under way. */
  busy: boolean;
  /** The editor dialog is open, and shows its own errors. */
  editing: boolean;
  /** An error of the page around this one, shown before the list's own. */
  error?: Error | null;
}) {
  const pulls = usePulls(opened);
  const [url, setUrl] = useState("");
  const words = search.toLowerCase().split(/\s+/);
  const items = (pulls.data ?? []).filter(
    (p) =>
      (!repo || p.repo === repo) &&
      words.every((w) => p.title.toLowerCase().includes(w)),
  );
  const buckets = Object.entries(Object.groupBy(items, (p) => p.group)).toSorted(
    ([a], [b]) => rank(a) - rank(b),
  );
  const shown = buckets.flatMap(([, rows]) => rows!);
  const pr = items.find((p) => p.url === url) ?? shown[0];
  return (
    <>
      <Alert error={error ?? pulls.error} hidden={editing} />
      <main className={css.list}>
        <header className={css.bar}>
          <h1 className={css.h1}>Pull Requests</h1>
          <span className="text-[13px] text-mute">{items.length}</span>
          <span className="flex-1" />
          <button
            type="button"
            className={css.btn + " " + css.quiet}
            disabled={busy || pulls.isFetching}
            onClick={refresh}
          >
            Refresh from GitHub
          </button>
        </header>
        <div className={css.filters}>{repoFilter}</div>
        <div className="flex-1 overflow-auto">
          {!items.length && (
            <p className={css.empty}>
              {pulls.isPending
                ? "Loading…"
                : search.trim()
                  ? "No pull requests match the search"
                  : "No open pull requests"}
            </p>
          )}
          {buckets.map(([g, rows]) => (
            <section key={g}>
              <Band count={rows!.length}>
                <Dot color={group(g)[1]} size={8} />
                {group(g)[0]}
              </Band>
              {rows!.map((p) => (
                <button
                  key={p.url}
                  type="button"
                  className={css.row}
                  aria-current={p === pr}
                  onClick={() => setUrl(p.url)}
                >
                  <span className="w-12 flex-none font-mono text-xs text-mute">
                    #{p.number}
                  </span>
                  <span className="min-w-0 flex-1 truncate">{p.title}</span>
                  <span
                    className="w-20 flex-none truncate text-right text-xs text-mute"
                    title={p.repo}
                  >
                    {short(p.repo)}
                  </span>
                  <CI state={p.ci} />
                </button>
              ))}
            </section>
          ))}
        </div>
      </main>
      {pr && (
        <article className={css.detail}>
          <div className={css.bar + " px-6 text-[12.5px] text-mute"}>
            <span className="font-mono">#{pr.number}</span>
            <span>·</span>
            <span className="truncate">{pr.repo}</span>
          </div>
          <div className={css.body}>
            <div className="flex flex-col items-start gap-2.5">
              <Chip tone={group(pr.group)[1]}>{group(pr.group)[0]}</Chip>
              <h2 className={css.h2}>{pr.title}</h2>
            </div>
            <dl className={css.grid + " m-0"}>
              <dt className={css.key}>CI</dt>
              <dd className="m-0 flex items-center gap-1.5">
                <CI state={pr.ci} />
                {readable(pr.ci)}
              </dd>
              <dt className={css.key}>Review</dt>
              <dd className="m-0">{readable(pr.review || "none")}</dd>
              <dt className={css.key}>Mergeability</dt>
              <dd className="m-0">{readable(pr.mergeable)}</dd>
            </dl>
          </div>
          <footer className={css.foot}>
            <a
              href={pr.url}
              target="_blank"
              rel="noreferrer"
              className={css.btn + " " + css.primary + " no-underline"}
            >
              Open on GitHub
              <Icon d="M6 4h6v6M12 4l-7 7" />
            </a>
          </footer>
        </article>
      )}
    </>
  );
}
