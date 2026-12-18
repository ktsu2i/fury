import { useState } from "react";
import { type PR, readable } from "./api";

export function PullRequests({
  items,
  sync,
  busy,
}: {
  items: PR[];
  sync: () => void;
  busy: boolean;
}) {
  const [url, setUrl] = useState("");
  const pr = items.find((p) => p.url === url) ?? items[0];
  return (
    <>
      <main>
        <header>
          <h1>Pull requests</h1>
          <button disabled={busy} onClick={sync}>
            Refresh from GitHub
          </button>
        </header>
        {!items.length && (
          <p className="empty">
            No pull requests cached. Refresh to load from GitHub.
          </p>
        )}
        {Object.entries(Object.groupBy(items, (p) => p.group)).map(
          ([group, rows]) => (
            <section key={group}>
              <h3>
                {readable(group)} · {rows!.length}
              </h3>
              {rows!.map((p) => (
                <button
                  key={p.url}
                  className="row"
                  aria-current={p === pr}
                  onClick={() => setUrl(p.url)}
                >
                  <small>
                    {p.repo} #{p.number} · CI {p.ci}
                  </small>
                  <strong>{p.title}</strong>
                  <small>
                    {p.review || "No review"} · {p.mergeable}
                  </small>
                </button>
              ))}
            </section>
          ),
        )}
      </main>
      {pr && (
        <article>
          <small>
            {pr.repo} #{pr.number}
          </small>
          <h2>{pr.title}</h2>
          <dl>
            {Object.entries({
              Status: pr.group,
              CI: pr.ci,
              Review: pr.review || "None",
              Mergeability: pr.mergeable,
            }).map(([key, value]) => (
              <div key={key}>
                <dt>{key}</dt>
                <dd>{readable(value)}</dd>
              </div>
            ))}
          </dl>
          <a href={pr.url} target="_blank" rel="noreferrer">
            Open on GitHub ↗
          </a>
        </article>
      )}
    </>
  );
}
