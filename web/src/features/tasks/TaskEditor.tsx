import { useState } from "react";
import * as Dialog from "@radix-ui/react-dialog";
import type { Write } from "../../lib/api";
import { submitOnModEnter } from "../../lib/keys";
import { css } from "../../ui/css";
import { Kbd } from "../../ui/Kbd";
import type { Config } from "../config/config";
import { LabelToggles } from "./labels";
import { patch, type Task, useTask } from "./tasks";

const label = "grid flex-auto gap-1.5 text-[14px] text-ink-soft";

export function TaskEditor({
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
  // The revision whose changes to the title or body the user agreed to
  // overwrite; other changes, such as an appended note, need no consent.
  const [overwrite, setOverwrite] = useState<string>();
  const conflict = !!overwrite;
  const latest = useTask(task?.id);
  // The task as it was when the editor opened, which the form starts from.
  const [opened, setOpened] = useState(latest.data);
  if (!opened && latest.data) setOpened(latest.data);
  return (
    <Dialog.Root open onOpenChange={close}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-10 bg-overlay" />
        <Dialog.Content
          className="fixed top-1/2 left-1/2 z-10 max-h-[95vh] w-[min(94vw,620px)] -translate-1/2 overflow-auto rounded-xl border border-edge bg-panel p-6 text-ink shadow-[0_8px_24px_var(--color-shadow)]"
          aria-describedby={undefined}
        >
          <Dialog.Title className="m-0 mb-4 text-[17px] font-semibold text-ink-strong">
            {task ? "Edit " + task.id : "New task"}
          </Dialog.Title>
          {task && !opened ? (
            <p role={latest.error ? "alert" : undefined} className="m-0 text-[14px] text-mute">
              {latest.error ? latest.error.message : "Loading…"}
            </p>
          ) : (
            <form
              className="flex flex-col gap-3"
              onKeyDown={submitOnModEnter}
              onSubmit={(e) => {
                e.preventDefault();
                const fields = Object.fromEntries(new FormData(e.currentTarget));
                if (opened) {
                  const now = latest.data!;
                  const changed = now.title !== opened.title || now.body !== opened.body;
                  if (changed && overwrite !== now.revision) setOverwrite(now.revision);
                  else write("edit", patch([now], fields), close);
                } else write("create", { ...fields, labels }, close);
              }}
            >
              <label className={label}>
                Title
                <input name="title" required defaultValue={opened?.title} className={css.input} />
              </label>
              <label className={label}>
                Body
                <textarea
                  name="body"
                  rows={8}
                  defaultValue={opened?.body}
                  placeholder="Write Markdown…"
                  className={css.input + " resize-y"}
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
                        className={css.input}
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
                        className={css.input + " pr-7"}
                      >
                        {cfg.priorities.values.map((p) => (
                          <option key={p}>{p}</option>
                        ))}
                      </select>
                    </label>
                    <label className={label}>
                      Status
                      <select name="status" className={css.input + " pr-7"}>
                        <option value="inbox">Inbox</option>
                        <option value="todo">Todo</option>
                      </select>
                    </label>
                  </div>
                  <LabelToggles
                    cfg={cfg}
                    labels={labels}
                    onToggle={(name, active, single) => {
                      const next = labels.filter(
                        (l) => l !== name && (!single || l.split(":")[0] !== name.split(":")[0]),
                      );
                      setLabels(active ? next : [...next, name]);
                    }}
                  />
                </>
              )}
              {conflict && (
                <p role="alert" className="m-0 text-[14px] text-warn">
                  The title or body changed while you were editing. Save again to overwrite it.
                </p>
              )}
              {error && (
                <p role="alert" className="m-0 text-[14px] text-bad">
                  {error}
                </p>
              )}
              <footer className="mt-2 flex justify-end gap-2">
                <Dialog.Close asChild>
                  <button type="button" className={css.btn + " " + css.ghost}>
                    Cancel
                  </button>
                </Dialog.Close>
                <button
                  type="submit"
                  aria-keyshortcuts="Meta+Enter Control+Enter"
                  className={css.btn + " " + css.primary}
                  disabled={busy}
                >
                  {task ? (conflict ? "Overwrite" : "Save changes") : "Create task"}{" "}
                  <Kbd dark>⌘↵</Kbd>
                </button>
              </footer>
            </form>
          )}
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
