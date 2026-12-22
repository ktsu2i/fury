import { type ReactNode, useEffect, useState } from "react";
import { hue } from "../../lib/color";
import { readable, repoWidth, short, title } from "../../lib/format";
import { isShortcut } from "../../lib/keys";
import { useSort } from "../../lib/sort";
import { Alert } from "../../ui/Alert";
import { Band } from "../../ui/Band";
import { Chip, Dot } from "../../ui/Chip";
import { css } from "../../ui/css";
import { Icon, icons } from "../../ui/Icon";
import { Kbd } from "../../ui/Kbd";
import { SortPicker } from "../../ui/SortPicker";
import { Markdown } from "../tasks/Markdown";
import { usePulls } from "./pulls";
import { prSorting, sortPulls } from "./sort";

// Ordered by a PR's lifecycle, as task statuses are.
const groups: Record<string, [string, string]> = {
  draft: ["Draft", "var(--color-gh-neutral)"],
  waiting_for_ci: ["Waiting for CI", "var(--color-gh-attention)"],
  awaiting_review: ["Awaiting Review", "var(--color-gh-accent)"],
  changes_needed: ["Changes Needed", "var(--color-gh-danger)"],
  ready_to_merge: ["Ready to Merge", "var(--color-gh-success)"],
  in_merge_queue: ["In Merge Queue", "var(--color-gh-attention)"],
};
const group = (g: string) => groups[g] ?? [title(g), hue(g)];
const order = Object.keys(groups);
const rank = (g: string) => (order.includes(g) ? order.indexOf(g) : order.length);

const checks: Record<string, [string, string, string]> = {
  success: ["var(--color-gh-success)", icons.ok, "CI passed"],
  failure: ["var(--color-gh-danger)", icons.fail, "CI failed"],
  pending: ["var(--color-gh-attention)", icons.running, "CI running"],
};
function CI({ state }: { state: string }) {
  const [color, d, label] = checks[state] ?? ["var(--color-mute)", icons.none, "No CI"];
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
  opened: string;
  repo: string;
  search: string;
  repoFilter: ReactNode;
  refresh: () => void;
  busy: boolean;
  editing: boolean;
  error?: Error | null;
}) {
  const pulls = usePulls(opened);
  const [url, setUrl] = useState("");
  const [open, setOpen] = useState(false);
  const [sort, setSort] = useSort(prSorting);
  const words = search.toLowerCase().split(/\s+/);
  const items = (pulls.data ?? []).filter(
    (p) => (!repo || p.repo === repo) && words.every((w) => p.title.toLowerCase().includes(w)),
  );
  const buckets = Object.entries(Object.groupBy(sortPulls(items, sort), (p) => p.group)).toSorted(
    ([a], [b]) => rank(a) - rank(b),
  );
  const width = repoWidth(items.map((p) => p.repo));
  const shown = buckets.flatMap(([, rows]) => rows!);
  const pr = items.find((p) => p.url === url) ?? shown[0];
  const pane = open && pr;
  useEffect(() => {
    if (editing) return;
    function move(step: 1 | -1) {
      const next = shown[(pr ? shown.indexOf(pr) : 0) + step];
      if (!next) return;
      setUrl(next.url);
      document.getElementById(next.url)?.scrollIntoView({ block: "nearest" });
    }
    function key(e: KeyboardEvent) {
      if (!isShortcut(e)) return;
      if (e.key === "j" || e.key === "ArrowDown") move(1);
      else if (e.key === "k" || e.key === "ArrowUp") move(-1);
      else if (e.key === " ") setOpen((o) => !o);
      else if (e.key === "Escape") setOpen(false);
      else if (e.key === "o" && pr) {
        // Holding the key down would open a tab per repeat.
        if (!e.repeat) window.open(pr.url, "_blank", "noreferrer");
      } else return;
      e.preventDefault();
    }
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  });
  return (
    <>
      <Alert error={error ?? pulls.error} hidden={editing} />
      <main className={css.list}>
        <header className={css.bar}>
          <h1 className={css.h1}>Pull Requests</h1>
          <span className="text-[14px] text-mute">{items.length}</span>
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
        <div className={css.filters}>
          {repoFilter}
          <SortPicker sorting={prSorting} sort={sort} onChange={setSort} />
        </div>
        <div className="flex-1 overflow-auto">
          {!items.length && (
            <p className={css.empty}>
              {pulls.isPending
                ? "Loading…"
                : search.trim()
                  ? "No pull requests match the search"
                  : "No open pull requests assigned to you"}
            </p>
          )}
          {buckets.map(([g, rows]) => (
            <section key={g}>
              <Band count={rows!.length} tone={group(g)[1]}>
                <Dot color={group(g)[1]} size={8} />
                {group(g)[0]}
              </Band>
              {rows!.map((p) => (
                <button
                  key={p.url}
                  id={p.url}
                  type="button"
                  className={css.row}
                  aria-current={p === pr}
                  onClick={() => {
                    setUrl(p.url);
                    setOpen(true);
                  }}
                >
                  <span
                    className="flex-none text-[13px] leading-5 wrap-break-word text-mute"
                    style={{ width }}
                    title={p.repo}
                  >
                    {short(p.repo)}
                  </span>
                  <span className="w-12 flex-none font-mono text-[13px] text-mute">
                    #{p.number}
                  </span>
                  <span className="min-w-0 flex-1 truncate">{p.title}</span>
                  {p.mergeable === "conflicting" && (
                    <Chip tone="var(--color-gh-danger)">conflicting</Chip>
                  )}
                  <CI state={p.ci} />
                </button>
              ))}
            </section>
          ))}
        </div>
      </main>
      {pane && (
        <article className={css.detail}>
          <div className={css.bar + " px-6 text-[13.5px] text-mute"}>
            <span className="font-mono">#{pr.number}</span>
            <span>·</span>
            <span className="min-w-0 leading-5 wrap-break-word">{pr.repo}</span>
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
            <hr className="m-0 h-px border-0 bg-line" />
            {/* PR templates leave HTML comments that GitHub hides. */}
            {pr.body.trim() ? (
              <Markdown text={pr.body} skipHtml />
            ) : (
              <p className="m-0 text-[14px] text-mute">No description provided.</p>
            )}
          </div>
          <footer className={css.foot}>
            <a
              href={pr.url}
              target="_blank"
              rel="noreferrer"
              aria-keyshortcuts="o"
              className={css.btn + " " + css.primary + " no-underline"}
            >
              Open on GitHub
              <Icon d="M6 4h6v6M12 4l-7 7" />
              <Kbd dark>O</Kbd>
            </a>
          </footer>
        </article>
      )}
    </>
  );
}
