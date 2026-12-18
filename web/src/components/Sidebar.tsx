import { Link, useRouterState, useSearch } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { api, keys } from "../lib/api";
import { ago, repoColor } from "../lib/format";
import { Icon, icons, Kbd, Logo } from "./ui";

const nav = [
  { to: "/inbox", label: "Inbox", icon: icons.inbox, count: "inbox" },
  { to: "/prs", label: "Pull Requests", icon: icons.pr, count: "prs" },
  { to: "/tasks", label: "Tasks", icon: icons.queue, count: "" },
] as const;

/**
 * Links are active when the path matches and every search key they set,
 * undefined ones included, equals the current one. So Inbox (q unset) is not
 * active while a view (q set) is, and "All" (repo unset) only without a repo.
 */
const activeOptions = { explicitUndefined: true };

function NavLink({ to, search, children }: { to: string; search: Record<string, string | undefined>; children: React.ReactNode }) {
  return (
    <Link
      to={to}
      search={search}
      activeOptions={activeOptions}
      activeProps={{ className: "bg-active text-ink-strong" }}
      inactiveProps={{ className: "text-ink-soft" }}
      className="flex h-[30px] items-center gap-2.5 rounded-md px-2.5 text-[13px] no-underline hover:bg-raised"
    >
      {children}
    </Link>
  );
}

export function Sidebar({ onSearch }: { onSearch: () => void }) {
  const { repo } = useSearch({ strict: false }) as { repo?: string };
  const path = useRouterState({ select: (s) => s.location.pathname });
  const { data } = useQuery({ queryKey: keys.sidebar(repo), queryFn: () => api.sidebar(repo), refetchInterval: 30_000 });

  return (
    <nav aria-label="fury" className="flex w-[232px] flex-none flex-col gap-0.5 overflow-y-auto border-r border-line bg-side px-2.5 py-3.5">
      <div className="flex items-center gap-2.5 px-2.5 pt-0.5 pb-3.5">
        <Logo />
        <span className="text-sm font-semibold text-ink-strong">fury</span>
      </div>
      <button
        type="button"
        onClick={onSearch}
        className="mb-3.5 flex h-8 cursor-pointer items-center gap-2 rounded-[7px] border border-[#232427] bg-panel px-3 text-[13px] text-mute"
      >
        <Icon d={icons.search} size={14} />
        <span className="flex-1 text-left">Search</span>
        <Kbd>/</Kbd>
      </button>

      {nav.map((n) => (
        <NavLink key={n.to} to={n.to} search={n.to === "/inbox" ? { repo, q: undefined } : { repo }}>
          <Icon d={n.icon} />
          <span className="flex-1">{n.label}</span>
          <span className="text-xs text-mute">{n.count && data ? data[n.count] || "" : ""}</span>
        </NavLink>
      ))}

      {data && data.views.length > 0 && (
        <>
          <div className="px-2.5 pt-[18px] pb-1.5 text-[11.5px] font-medium text-mute">Views</div>
          {data.views.map((v) => (
            <NavLink key={v.name + v.query} to="/inbox" search={{ repo, q: v.query }}>
              <Icon d={icons.filter} />
              <span className="flex-1 truncate">{v.name}</span>
              <span className="text-xs text-mute">{v.count || ""}</span>
            </NavLink>
          ))}
        </>
      )}

      <div className="px-2.5 pt-[18px] pb-1.5 text-[11.5px] font-medium text-mute">Repositories</div>
      <RepoLink path={path} label="All" color="#8A8F98" count={data?.repositories.reduce((n, r) => n + r.open, 0)} />
      {data?.repositories.map((r) => (
        <RepoLink key={r.id} path={path} repo={r.full_name} label={r.name} color={repoColor(r.name)} count={r.open} />
      ))}

      <div className="mt-auto flex flex-col gap-1 border-t border-line px-2.5 pt-3 pb-0.5 text-xs text-mute">
        <div className="font-mono">{data?.address ?? location.host}</div>
        <SyncStatus syncing={!!data?.syncing} error={data?.sync_error} last={data?.last_synced_at ?? ""} />
      </div>
    </nav>
  );
}

/** Keeps the screen and its query, switches the repository and drops the selection. */
function RepoLink(p: { path: string; repo?: string; label: string; color: string; count?: number }) {
  return (
    <Link
      to={p.path}
      // sel is left out rather than set to undefined, so it plays no part in being active.
      search={({ sel: _, ...s }: Record<string, unknown>) => ({ ...s, repo: p.repo })}
      activeOptions={activeOptions}
      activeProps={{ className: "bg-active" }}
      className="flex h-[30px] items-center gap-2.5 rounded-md px-2.5 text-[13px] text-ink-soft no-underline hover:bg-raised"
    >
      <span aria-hidden className="mx-1 size-2 rounded-[2px]" style={{ background: p.color }} />
      <span className="flex-1 truncate">{p.label}</span>
      <span className="text-xs text-mute">{p.count || ""}</span>
    </Link>
  );
}

function SyncStatus({ syncing, error, last }: { syncing: boolean; error?: string; last: string }) {
  const color = error ? "#E5484D" : syncing ? "#F5A524" : last ? "#3FB950" : "#5B5F66";
  const text = syncing ? "Syncing with GitHub…" : error ? "GitHub sync failed" : last ? `Synced with GitHub ${ago(last)}` : "Not synced with GitHub";
  return (
    <div className="flex items-center gap-1.5" title={error}>
      <span aria-hidden className="size-1.5 rounded-full" style={{ background: color }} />
      {text}
    </div>
  );
}
