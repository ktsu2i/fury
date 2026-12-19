import { useEffect, useRef } from "react";
import { title } from "../lib/format";
import { isShortcut } from "../lib/keys";
import { useTheme } from "../lib/theme";
import { css } from "../ui/css";
import { Icon, icons } from "../ui/Icon";
import { Kbd } from "../ui/Kbd";

const pages = [
  ["Inbox", icons.inbox],
  ["Tasks", icons.tasks],
  ["Pull Requests", icons.pr],
] as const;
export type Page = (typeof pages)[number][0];

const nav =
  "flex h-8 w-full cursor-pointer items-center gap-2.5 rounded-md border-0 bg-transparent px-2.5 text-left text-[14px] text-ink-soft hover:bg-raised aria-[current=true]:bg-active aria-[current=true]:text-ink-strong max-lg:w-auto max-lg:whitespace-nowrap";
const heading = "m-0 px-2.5 pt-[18px] pb-1.5 text-[12.5px] font-medium text-mute max-lg:hidden";
const shortcuts = [
  ["A", "Accept"],
  ["X", "Dismiss"],
  ["Space", "Select"],
  ["1–6", "Set status"],
  ["U", "Undo"],
];

export function Sidebar({
  page,
  view,
  views,
  counts,
  search,
  onSearch,
  onNew,
  onNavigate,
  editing,
}: {
  page: Page;
  view: string;
  views: { name: string; query: string }[];
  counts: Record<Page, number | undefined>;
  search: string;
  onSearch: (search: string) => void;
  onNew: () => void;
  onNavigate: (page: Page, query?: string) => void;
  editing: boolean;
}) {
  const box = useRef<HTMLInputElement>(null);
  useEffect(() => {
    if (editing) return;
    function key(e: KeyboardEvent) {
      if (e.key !== "/" || !isShortcut(e)) return;
      box.current?.focus();
      e.preventDefault();
    }
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  }, [editing]);
  const [theme, toggleTheme] = useTheme();
  const prs = page === "Pull Requests";
  return (
    <nav
      aria-label="fury"
      className="flex min-h-0 flex-col gap-0.5 overflow-auto border-line bg-side px-2.5 py-3.5 max-lg:flex-row max-lg:flex-wrap max-lg:items-center max-lg:border-b lg:border-r"
    >
      <div className="flex items-center gap-2.5 px-2.5 pt-0.5 pb-3.5 text-[15px] font-semibold text-ink-strong max-lg:pb-0.5">
        <img width="24" height="24" src="/favicon.svg" alt="" />
        <span className="flex-1">fury</span>
        <button
          type="button"
          aria-label={"Theme: " + title(theme)}
          title={"Theme: " + title(theme)}
          className="flex size-7 cursor-pointer items-center justify-center rounded-md border-0 bg-transparent p-0 text-mute hover:bg-raised hover:text-ink-soft"
          onClick={toggleTheme}
        >
          <Icon d={icons[theme]} />
        </button>
      </div>
      <div className="mb-3.5 flex gap-1.5 max-lg:mb-0">
        <label className="flex h-8 min-w-0 flex-1 cursor-text items-center gap-2 rounded-[7px] border border-line bg-panel px-3 text-[14px] text-mute transition-colors focus-within:border-ring focus-within:bg-raised focus-within:ring-2 focus-within:ring-halo">
          <Icon d={icons.search} />
          <input
            ref={box}
            type="search"
            aria-label="Search"
            placeholder="Search"
            value={search}
            onChange={(e) => onSearch(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Escape") e.currentTarget.blur();
            }}
            className="h-full min-w-0 flex-1 border-0 bg-transparent p-0 text-ink shadow-none outline-none placeholder:text-mute"
          />
          {!search && <Kbd>/</Kbd>}
        </label>
        <button
          type="button"
          aria-label="New task"
          title="New task"
          className={css.btn + " border border-line bg-panel px-2 text-ink-soft hover:bg-raised"}
          onClick={onNew}
        >
          <Icon d={icons.plus} />
        </button>
      </div>
      {pages.map(([name, d]) => (
        <button
          key={name}
          type="button"
          className={nav}
          aria-current={page === name && !view}
          onClick={() => onNavigate(name)}
        >
          <Icon d={d} />
          <span className="flex-1">{name}</span>
          <span className="text-[13px] text-mute">{counts[name]}</span>
        </button>
      ))}
      {views.length ? <h2 className={heading}>Views</h2> : null}
      {views.map((v) => (
        <button
          key={v.name}
          type="button"
          className={nav}
          title={v.query}
          aria-current={page === "Tasks" && view === v.name}
          onClick={() => onNavigate("Tasks", v.query)}
        >
          <Icon d={icons.view} />
          <span className="flex-1">{v.name}</span>
        </button>
      ))}
      <div className="mt-auto flex flex-col gap-1 border-t border-line px-2.5 pt-3 pb-0.5 text-[13px] leading-relaxed text-mute max-lg:hidden">
        {!prs && (
          <dl className="m-0 mb-1 grid grid-cols-[auto_1fr] items-center gap-x-2.5 gap-y-1">
            {shortcuts.map(([k, label]) => (
              <div key={k} className="contents">
                <dt>
                  <Kbd>{k}</Kbd>
                </dt>
                <dd className="m-0">{label}</dd>
              </div>
            ))}
          </dl>
        )}
        <span className="font-mono">{location.host}</span>
      </div>
    </nav>
  );
}
