import { type ReactNode, useState } from "react";
import * as Dialog from "@radix-ui/react-dialog";
import { Markdown } from "./features/tasks/Markdown";
import {
  type Task,
  type Config,
  type Write,
  statuses,
  patch,
} from "./api";
import {
  Kbd,
  LabelChip,
  Priority,
  StatusMark,
  statusTone,
  ago,
  css,
  labelColor,
  short,
  title,
} from "./ui";

const select =
  "h-7 cursor-pointer rounded-md border border-edge-soft bg-panel pr-7 pl-2 text-[13px] text-ink";

export function Status({
  value,
  onChange,
}: {
  value?: string;
  onChange: (status: string) => void;
}) {
  return (
    <select
      aria-label="Set status"
      className={select + " font-medium"}
      style={value ? statusTone(value) : undefined}
      value={value ?? ""}
      onChange={(e) => onChange(e.target.value)}
    >
      {!value && (
        <option value="" disabled>
          Set status…
        </option>
      )}
      {statuses.map((s) => (
        <option key={s} value={s}>
          {title(s)}
        </option>
      ))}
    </select>
  );
}

function Labels({
  cfg,
  labels,
  onToggle,
}: {
  cfg: Config;
  labels: string[];
  onToggle: (name: string, active: boolean, single: boolean) => void;
}) {
  return (
    <div className="flex flex-wrap gap-1.5">
      {cfg.labels?.map((g) =>
        g.values.map((v) => {
          const name = g.name + ":" + v.name;
          const active = labels.includes(name);
          return (
            <button
              type="button"
              key={name}
              aria-pressed={active}
              title={v.description}
              onClick={() => onToggle(name, active, g.single)}
              className="inline-flex h-[22px] cursor-pointer items-center gap-[5px] rounded-full border border-dashed border-edge bg-transparent px-2 text-[11.5px] whitespace-nowrap text-mute hover:text-ink-soft aria-pressed:border-solid aria-pressed:border-edge-soft aria-pressed:text-ink-soft"
            >
              <span
                aria-hidden="true"
                className="size-1.5 rounded-full"
                style={{ background: active ? labelColor(name) : "#3a3c42" }}
              />
              {name}
            </button>
          );
        }),
      )}
    </div>
  );
}

/**
 * The detail pane's labels: only the task's own, each removable, with the
 * full list a click away for adding or switching.
 */
function LabelPicker({
  cfg,
  labels,
  onToggle,
}: {
  cfg: Config;
  labels: string[];
  onToggle: (name: string, active: boolean) => void;
}) {
  const [editing, setEditing] = useState(false);
  const small =
    "inline-flex h-[22px] cursor-pointer items-center gap-1 rounded-full border border-edge-soft bg-transparent px-2 text-[11.5px] whitespace-nowrap text-mute hover:text-ink";
  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap items-center gap-1.5">
        {labels.map((l) => (
          <span
            key={l}
            className="inline-flex h-[22px] items-center gap-[5px] rounded-full border border-edge-soft pr-1 pl-2 text-[11.5px] whitespace-nowrap text-ink-soft"
          >
            <span
              aria-hidden="true"
              className="size-1.5 rounded-full"
              style={{ background: labelColor(l) }}
            />
            {l}
            <button
              type="button"
              aria-label={"Remove " + l}
              onClick={() => onToggle(l, true)}
              className="flex size-4 cursor-pointer items-center justify-center rounded-full border-0 bg-transparent p-0 text-mute hover:bg-raised hover:text-ink"
            >
              <svg width="8" height="8" viewBox="0 0 8 8" stroke="currentColor" strokeWidth="1.4" strokeLinecap="round" aria-hidden="true">
                <path d="M1.5 1.5l5 5M6.5 1.5l-5 5" />
              </svg>
            </button>
          </span>
        ))}
        {!labels.length && !editing && (
          <span className="text-[13px] text-mute">No labels</span>
        )}
        <button
          type="button"
          aria-expanded={editing}
          onClick={() => setEditing(!editing)}
          className={small}
        >
          {editing ? "Done" : "Edit labels"}
        </button>
      </div>
      {editing && (
        <div className="rounded-lg border border-line bg-panel p-2">
          <Labels cfg={cfg} labels={labels} onToggle={onToggle} />
        </div>
      )}
    </div>
  );
}

/** One line of the Inbox or Tasks list. */
export function Row({
  task: t,
  current,
  checkbox,
  onOpen,
}: {
  task: Task;
  current: boolean;
  /** The Inbox's selection box; rows without one show their status. */
  checkbox?: ReactNode;
  onOpen: () => void;
}) {
  return (
    <div
      id={t.id}
      className={
        "flex items-center border-b border-line-soft pl-4 hover:bg-focus" +
        (current ? " bg-focus shadow-[inset_2px_0_0_var(--color-accent)]" : "")
      }
      aria-current={current}
    >
      {checkbox}
      <button
        type="button"
        onClick={onOpen}
        className="flex h-10 min-w-0 flex-1 cursor-pointer items-center gap-3 border-0 bg-transparent pr-5 pl-3 text-left text-[13.5px] text-ink"
      >
        {!checkbox && (
          <span role="img" aria-label={title(t.status)} className="flex">
            <StatusMark status={t.status} size={14} />
          </span>
        )}
        <Priority value={t.priority} />
        <span className="w-[72px] flex-none font-mono text-xs text-mute">
          {t.id}
        </span>
        <span className="min-w-0 flex-1 truncate">{t.title}</span>
        <span className="flex flex-none gap-1.5 max-md:hidden">
          {t.labels?.map((l) => <LabelChip key={l} label={l} />)}
        </span>
        <span
          className="w-20 flex-none truncate text-right text-xs text-mute"
          title={t.repo}
        >
          {short(t.repo)}
        </span>
        <span className="w-[72px] flex-none text-right text-xs text-mute max-sm:hidden">
          {ago(t.updated_at)}
        </span>
      </button>
    </div>
  );
}

const field =
  "w-full rounded-[7px] border border-edge bg-bg px-[11px] py-[7px] text-sm text-ink";
const label = "grid flex-auto gap-1.5 text-[13px] text-ink-soft";

export function Editor({
  task,
  cfg,
  repo,
  write,
  close,
  error,
  busy,
}: {
  task?: Task;
  cfg: Config;
  repo: string;
  write: Write;
  close: () => void;
  error?: string;
  busy: boolean;
}) {
  const [labels, setLabels] = useState<string[]>([]);
  return (
    <Dialog.Root open onOpenChange={close}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-10 bg-black/60" />
        <Dialog.Content
          className="fixed top-1/2 left-1/2 z-10 max-h-[95vh] w-[min(94vw,620px)] -translate-1/2 overflow-auto rounded-xl border border-edge bg-panel p-6 text-ink shadow-[0_8px_24px_rgba(0,0,0,.45)]"
          aria-describedby={undefined}
        >
          <Dialog.Title className="m-0 mb-4 text-base font-semibold text-ink-strong">
            {task ? "Edit " + task.id : "New task"}
          </Dialog.Title>
          <form
            className="flex flex-col gap-3"
            onSubmit={(e) => {
              e.preventDefault();
              const fields = Object.fromEntries(new FormData(e.currentTarget));
              if (task) write("edit", patch([task], fields), close);
              else write("create", { ...fields, labels }, close);
            }}
          >
            <label className={label}>
              Title
              <input
                name="title"
                required
                defaultValue={task?.title}
                className={field}
              />
            </label>
            <label className={label}>
              Body
              <textarea
                name="body"
                rows={8}
                defaultValue={task?.body}
                placeholder="Write Markdown…"
                className={field + " resize-y"}
              />
            </label>
            {!task && (
              <>
                <div className="flex flex-wrap gap-3">
                  <label className={label}>
                    Repository
                    <input
                      name="repo"
                      placeholder="owner/name"
                      list="repos"
                      defaultValue={repo}
                      className={field}
                    />
                  </label>
                  <datalist id="repos">
                    {cfg.repos.map((r) => (
                      <option key={r}>{r}</option>
                    ))}
                  </datalist>
                  <label className={label}>
                    Priority
                    <select
                      name="priority"
                      defaultValue={cfg.priorities.default}
                      className={field + " pr-7"}
                    >
                      {cfg.priorities.values.map((p) => (
                        <option key={p}>{p}</option>
                      ))}
                    </select>
                  </label>
                  <label className={label}>
                    Status
                    <select name="status" className={field + " pr-7"}>
                      <option value="inbox">Inbox</option>
                      <option value="todo">Todo</option>
                    </select>
                  </label>
                </div>
                <Labels
                  cfg={cfg}
                  labels={labels}
                  onToggle={(name, active, single) => {
                    const next = labels.filter(
                      (l) =>
                        l !== name &&
                        (!single || l.split(":")[0] !== name.split(":")[0]),
                    );
                    setLabels(active ? next : [...next, name]);
                  }}
                />
              </>
            )}
            {error && (
              <p role="alert" className="m-0 text-[13px] text-bad">
                {error}
              </p>
            )}
            <footer className="mt-2 flex justify-end gap-2">
              <Dialog.Close asChild>
                <button type="button" className={css.btn + " " + css.ghost}>
                  Cancel
                </button>
              </Dialog.Close>
              <button className={css.btn + " " + css.primary} disabled={busy}>
                {task ? "Save changes" : "Create task"}
              </button>
            </footer>
          </form>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}

export function Detail({
  task: t,
  cfg,
  write,
  edit,
  busy,
}: {
  task: Task;
  cfg: Config;
  write: Write;
  edit: () => void;
  busy: boolean;
}) {
  const change = (fields: object) => write("edit", patch([t], fields));
  const [note, setNote] = useState("");
  const updated = ago(t.updated_at);
  return (
    <article className={css.detail}>
      <div className={css.bar + " px-6 text-[12.5px] text-mute"}>
        <span className="font-mono">{t.id}</span>
        <span>·</span>
        <span className="truncate">{short(t.repo)}</span>
        <span className="flex-1" />
        {updated && <span>Updated {updated}</span>}
        <button
          type="button"
          onClick={edit}
          className={css.btn + " " + css.quiet + " h-7"}
        >
          Edit
        </button>
      </div>
      <div className={css.body}>
        <h2 className={css.h2}>{t.title}</h2>
        <div className={css.grid}>
          <span className={css.key}>Status</span>
          <span className="flex items-center gap-2">
            <StatusMark status={t.status} />
            <Status value={t.status} onChange={(status) => change({ status })} />
          </span>
          <span className={css.key}>Priority</span>
          <span className="flex items-center gap-2">
            <Priority value={t.priority} />
            <select
              aria-label="Priority"
              className={select}
              value={t.priority}
              onChange={(e) => change({ priority: e.target.value })}
            >
              {cfg.priorities.values.map((p) => (
                <option key={p}>{p}</option>
              ))}
            </select>
          </span>
          <span className={css.key + " self-start pt-0.5"}>Labels</span>
          <LabelPicker
            cfg={cfg}
            labels={t.labels ?? []}
            onToggle={(name, active) =>
              change({ [active ? "remove" : "add"]: [name] })
            }
          />
          <span className={css.key}>Repository</span>
          <span className="truncate">{t.repo}</span>
        </div>
        <hr className="m-0 h-px border-0 bg-line" />
        <Markdown
          text={t.body}
          onToggle={(index, checked) => change({ checklist: { index, checked } })}
        />
        <hr className="m-0 h-px border-0 bg-line" />
        <section aria-label="Notes" className="flex flex-col gap-2.5">
          <h3 className="m-0 text-xs font-medium text-mute">Notes</h3>
          {t.notes && (
            <div className="rounded-lg border border-line bg-panel px-3.5 py-3 [&>div]:text-[13px]">
              <Markdown text={t.notes} />
            </div>
          )}
          <form
            className="flex flex-col gap-2"
            onSubmit={(e) => {
              e.preventDefault();
              write("edit", patch([t], { note }), () => setNote(""));
            }}
          >
            <textarea
              rows={3}
              placeholder="Add a note…"
              aria-label="Note"
              value={note}
              onChange={(e) => setNote(e.target.value)}
              className={field + " resize-y text-[13px]"}
            />
            <div className="flex justify-end">
              <button
                className={css.btn + " " + css.ghost}
                disabled={busy || !note.trim()}
              >
                Append note
              </button>
            </div>
          </form>
        </section>
      </div>
      <footer className={css.foot}>
        {t.status === "inbox" && (
          <>
            <button
              type="button"
              disabled={busy}
              onClick={() => change({ status: "todo" })}
              className={css.btn + " " + css.primary}
            >
              Accept <Kbd dark>A</Kbd>
            </button>
            <button
              type="button"
              disabled={busy}
              onClick={() => change({ status: "dismissed" })}
              className={css.btn + " " + css.ghost}
            >
              Dismiss <Kbd>X</Kbd>
            </button>
          </>
        )}
        {(t.status === "dismissed" || t.status === "done") && (
          <button
            type="button"
            disabled={busy}
            onClick={() =>
              change({ status: t.status === "dismissed" ? "inbox" : "todo" })
            }
            className={css.btn + " " + css.primary}
          >
            {t.status === "dismissed" ? "Restore to Inbox" : "Reopen"}
          </button>
        )}
        <span className="flex-1" />
        <span className="flex items-center gap-1.5 text-xs text-mute">
          <Kbd>J</Kbd>
          <Kbd>K</Kbd>
          Navigate
        </span>
      </footer>
    </article>
  );
}
