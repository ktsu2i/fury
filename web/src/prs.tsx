import { type ReactNode, useState } from "react";
import { type PR, readable } from "./api";
import { Band, Chip, Dot, Icon, css, hue, icons, short, title } from "./ui";

const groups: Record<string, [string, string]> = {
  ready_to_merge: ["Ready to merge", "#3fb950"],
  needs_my_review: ["Needs my review", "#3e9bf2"],
  needs_fixes: ["Needs fixes", "#f5a524"],
  waiting_for_ci: ["Waiting for CI", "#8a8f98"],
  draft: ["Draft", "#5b5f66"],
  // GitHub's purple for merged PRs.
  merged: ["Merged", "#a371f7"],
  // GitHub's red for closed PRs.
  closed: ["Closed", "#f85149"],
};
const group = (g: string) => groups[g] ?? [title(g), hue(g)];
/** Groups in this order; any the server adds later go last. */
const order = Object.keys(groups);
const rank = (g: string) =>
  order.includes(g) ? order.indexOf(g) : order.length;
/** Finished PRs, folded until opened. */
export const finished = ["merged", "closed"];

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

export function PullRequests({
  items,
  filter,
  sync,
  busy,
  searching,
}: {
  items: PR[];
  /** Whether the sidebar's search narrows the list. */
  searching?: boolean;
  /** The repository filter, shown above the list. */
  filter: ReactNode;
  sync: () => void;
  busy: boolean;
}) {
  const [url, setUrl] = useState("");
  const [unfolded, setUnfolded] = useState<string[]>([]);
  const buckets = Object.entries(Object.groupBy(items, (p) => p.group)).sort(
    ([a], [b]) => rank(a) - rank(b),
  );
  // Fold finished PRs, unless they are all there is.
  const folds = (g: string) =>
    finished.includes(g) && buckets.some(([o]) => !finished.includes(o));
  const folded = (g: string) => folds(g) && !unfolded.includes(g);
  const shown = buckets.flatMap(([g, rows]) => (folded(g) ? [] : rows!));
  const pr = items.find((p) => p.url === url) ?? shown[0];
  const open = items.filter((p) => !finished.includes(p.group)).length;
  return (
    <>
      <main className={css.list}>
        <header className={css.bar}>
          <h1 className={css.h1}>Pull Requests</h1>
          <span className="text-[13px] text-mute">{open}</span>
          <span className="flex-1" />
          <button
            type="button"
            className={css.btn + " " + css.quiet}
            disabled={busy}
            onClick={sync}
          >
            Refresh from GitHub
          </button>
        </header>
        <div className={css.filters}>{filter}</div>
        <div className="flex-1 overflow-auto">
          {!items.length && (
            <p className={css.empty}>
              {searching
                ? "No pull requests match the search"
                : "No pull requests cached. Refresh to load from GitHub."}
            </p>
          )}
          {buckets.map(([g, rows]) => (
            <section key={g}>
              <Band
                count={rows!.length}
                open={!folded(g)}
                onToggle={
                  folds(g)
                    ? () =>
                        setUnfolded((u) =>
                          u.includes(g) ? u.filter((x) => x !== g) : [...u, g],
                        )
                    : undefined
                }
              >
                <Dot color={group(g)[1]} size={8} />
                {group(g)[0]}
              </Band>
              {!folded(g) && rows!.map((p) => (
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
