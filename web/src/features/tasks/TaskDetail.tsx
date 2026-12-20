import { useState } from "react";
import type { Write } from "../../lib/api";
import { ago, short } from "../../lib/format";
import { submitOnModEnter } from "../../lib/keys";
import { css } from "../../ui/css";
import { Kbd } from "../../ui/Kbd";
import type { Config } from "../config/config";
import { LabelPicker } from "./labels";
import { Markdown } from "./Markdown";
import { Priority } from "./Priority";
import { StatusMark, StatusSelect } from "./status";
import { patch, type Task, useTask } from "./tasks";

export function TaskDetail({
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
  const full = useTask(t.id);
  const updated = ago(t.updated_at);
  return (
    <article className={css.detail}>
      <div className={css.bar + " px-6 text-[13.5px] text-mute"}>
        <span className="font-mono">{t.id}</span>
        <span>·</span>
        <span className="min-w-0 leading-5 wrap-break-word">{short(t.repo)}</span>
        <span className="flex-1" />
        {updated && <span>Updated {updated}</span>}
        <button
          type="button"
          aria-label="Edit"
          title="Edit (E)"
          onClick={edit}
          className={css.btn + " " + css.quiet + " h-7 gap-1.5"}
        >
          Edit <Kbd>E</Kbd>
        </button>
      </div>
      <div className={css.body}>
        <h2 className={css.h2}>{t.title}</h2>
        <div className={css.grid}>
          <span className={css.key}>Status</span>
          <span className="flex items-center gap-2">
            <StatusMark status={t.status} />
            <StatusSelect value={t.status} onChange={(status) => change({ status })} />
          </span>
          <span className={css.key}>Priority</span>
          <span className="flex items-center gap-2">
            <Priority value={t.priority} />
            <select
              aria-label="Priority"
              className={css.select}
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
            onToggle={(name, active) => change({ [active ? "remove" : "add"]: [name] })}
          />
          <span className={css.key}>Repository</span>
          <span className="min-w-0 wrap-break-word">{t.repo}</span>
        </div>
        <hr className="m-0 h-px border-0 bg-line" />
        {full.error && (
          <p role="alert" className="m-0 text-[14px] text-bad">
            {full.error.message}
          </p>
        )}
        <Markdown
          text={full.data?.body ?? ""}
          onToggle={(line, checked) => change({ checklist: { line, checked } })}
        />
        <hr className="m-0 h-px border-0 bg-line" />
        <section aria-label="Notes" className="flex flex-col gap-2.5">
          <h3 className="m-0 text-[13px] font-medium text-mute">Notes</h3>
          {full.data?.notes && (
            <div className="rounded-lg border border-line bg-panel px-3.5 py-3 [&>div]:text-[14px]">
              <Markdown text={full.data.notes} />
            </div>
          )}
          <form
            className="flex flex-col gap-2"
            onKeyDown={submitOnModEnter}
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
              className={css.input + " resize-y text-[14px]"}
            />
            <div className="flex justify-end">
              <button
                type="submit"
                aria-keyshortcuts="Meta+Enter Control+Enter"
                className={css.btn + " " + css.ghost}
                disabled={busy || !note.trim()}
              >
                Append note <Kbd>⌘↵</Kbd>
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
            onClick={() => change({ status: t.status === "dismissed" ? "inbox" : "todo" })}
            className={css.btn + " " + css.primary}
          >
            {t.status === "dismissed" ? "Restore to Inbox" : "Reopen"}
          </button>
        )}
        <span className="flex-1" />
        <span className="flex items-center gap-1.5 text-[13px] text-mute">
          <Kbd>J</Kbd>
          <Kbd>K</Kbd>
          Navigate
        </span>
      </footer>
    </article>
  );
}
