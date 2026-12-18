import { useState } from "react";
import * as Dialog from "@radix-ui/react-dialog";
import { Markdown } from "./features/tasks/Markdown";
import {
  type Task,
  type Config,
  type Write,
  statuses,
  readable,
  patch,
} from "./api";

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
          {readable(s)}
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
    <div className="cluster">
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
            >
              {name}
            </button>
          );
        }),
      )}
    </div>
  );
}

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
        <Dialog.Overlay className="shade" />
        <Dialog.Content className="editor" aria-describedby={undefined}>
          <Dialog.Title>{task ? "Edit " + task.id : "New task"}</Dialog.Title>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              const fields = Object.fromEntries(new FormData(e.currentTarget));
              if (task) write("edit", patch([task], fields), close);
              else write("create", { ...fields, labels }, close);
            }}
          >
            <label>
              Title
              <input name="title" required defaultValue={task?.title} />
            </label>
            <label>
              Body
              <textarea
                name="body"
                rows={8}
                defaultValue={task?.body}
                placeholder="Write Markdown…"
              />
            </label>
            {!task && (
              <>
                <div className="cluster">
                  <label>
                    Repository
                    <input
                      name="repo"
                      placeholder="owner/name"
                      list="repos"
                      defaultValue={repo}
                    />
                  </label>
                  <datalist id="repos">
                    {cfg.repos.map((r) => (
                      <option key={r}>{r}</option>
                    ))}
                  </datalist>
                  <label>
                    Priority
                    <select
                      name="priority"
                      defaultValue={cfg.priorities.default}
                    >
                      {cfg.priorities.values.map((p) => (
                        <option key={p}>{p}</option>
                      ))}
                    </select>
                  </label>
                  <label>
                    Status
                    <select name="status">
                      <option>inbox</option>
                      <option>todo</option>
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
            {error && <p role="alert">{error}</p>}
            <footer>
              <Dialog.Close asChild>
                <button type="button">Cancel</button>
              </Dialog.Close>
              <button className="primary" disabled={busy}>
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
  return (
    <article>
      <header>
        <small>
          {t.id} · {t.repo}
        </small>
        <button onClick={edit}>Edit</button>
      </header>
      <h2>{t.title}</h2>
      <small>Updated {new Date(t.updated_at).toLocaleString()}</small>
      <div className="cluster">
        <Status value={t.status} onChange={(status) => change({ status })} />
        <select
          aria-label="Priority"
          value={t.priority}
          onChange={(e) => change({ priority: e.target.value })}
        >
          {cfg.priorities.values.map((p) => (
            <option key={p}>{p}</option>
          ))}
        </select>
      </div>
      <Labels
        cfg={cfg}
        labels={t.labels ?? []}
        onToggle={(name, active) =>
          change({ [active ? "remove" : "add"]: [name] })
        }
      />
      <section>
        <Markdown
          text={t.body}
          onToggle={(index, checked) =>
            change({ checklist: { index, checked } })
          }
        />
      </section>
      <section>
        <h3>Notes</h3>
        <Markdown text={t.notes} />
      </section>
      <form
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
        />
        <footer>
          <button disabled={busy || !note.trim()}>Append note</button>
        </footer>
      </form>
    </article>
  );
}
