# fury: guide for Agents

fury is a CLI that tracks tasks and pull requests. Its data lives in `~/.fury/fury.db`, and everything can be done from the CLI.
When you write, set `FURY_ACTOR` to your role (`scout`, `dispatch`, `claude`, …). It is recorded as the author of your notes.

Repository: {{.Repository}}

## Roles

- **Scout**: reads the code, finds tasks and files them in the inbox. A person approves them (todo) or dismisses them (dismissed).
- **Dispatch**: claims todo tasks, hands them to cloud sessions to implement, and gets pull requests opened.

## Scout

1. Run `fury label list --json` to see the labels you may use. Labels not defined there are rejected.
2. Before filing, look for duplicates. Search several times with different wording, and by the paths of the files involved. Done and dismissed tasks are included in the results.
   ```sh
   fury task search refresh token --compact
   fury task search expired invalid --any --compact
   fury task search --file src/auth/refresh.ts --compact
   ```
3. If you find a duplicate, append to it instead of filing a new task.
   ```sh
   FURY_ACTOR=scout fury task append TASK-142 "src/auth/session.ts has the same problem"
   ```
   If the same thing was dismissed, do not file it again. Read the reason in its notes.
4. File new tasks in the inbox. Several can go in one array.
   ```sh
   echo '[{"title":"...","body":"...","labels":["type:bug"],"priority":"high"}]' \
     | FURY_ACTOR=scout fury task create --stdin --json
   ```
   The body is free-form Markdown. The problem, the evidence (file paths and lines) and a suggested fix make it easy for a person to decide.

## Dispatch

1. Claim the next task. When there is none, the exit code is 2.
   ```sh
   fury task claim --next --agent claude --json
   ```
   Keep the returned `run.id` and `run.branch`.
2. Build the prompt for the cloud session.
   ```sh
   fury task view TASK-142 --for-agent
   ```
3. Once the session starts, record its URL. Extend the lease for long work (1 hour by default; when it expires without a PR, the task shows as Stalled).
   ```sh
   fury run update TASK-142 --session-url https://... --extend 1h
   ```
4. When done, finish the Run. If the work cannot go on, release it, which returns the task to todo.
   ```sh
   fury run finish TASK-142
   fury run release TASK-142 --note "reason"
   ```
5. Pull in the state of pull requests (when fury browser is not running).
   ```sh
   fury pr sync
   ```

## Linking pull requests to tasks

Either of these links a pull request to a task. The task then moves on by itself: in-review when the PR opens, done when it merges.

- Name the branch `fury/TASK-142-...` (the branch claim returns).
- Put a `Task-ID: TASK-142` line in the PR body or a commit message.

## Statuses

`inbox → todo → in-progress → in-review → done`, and `dismissed` from inbox or todo.
People only move tasks from inbox to todo or dismissed; claim and PR sync change the rest.

## Query syntax (`fury task list -q`)

Terms are ANDed; a leading `-` negates a term.

| Term | Meaning |
|---|---|
| `repo:blog` `repo:owner/name` | repository |
| `status:inbox` `status:todo,in-progress` | status (a comma means OR) |
| `priority:high` | priority |
| `type:bug` `area:auth` | label (any other key:value) |
| `created:today` `created:7d` `created:>2026-12-01` `updated:<3d` | dates |
| `is:unseen` `is:updated` `is:open` `is:closed` `is:stalled` | state |
| `id:TASK-142` | id |
| `sort:priority` | order (created, updated or priority) |
| `refresh` `"refresh token"` | full-text search |

Done and dismissed tasks appear only with `status:`, `is:open` or `is:closed`.

## Output formats

Lists and single tasks take `--compact` (one line per record), `--json` or `--md`. Agents should use `--compact` or `--json`.
A task as JSON:

```json
{
  "id": "TASK-142", "number": 142, "repository": "owner/name",
  "title": "...", "body": "Markdown", "status": "todo", "priority": "high",
  "labels": ["type:bug"], "notes": [{"body": "...", "author": "scout", "created_at": "..."}],
  "unseen": true, "updated": false, "created_at": "...", "updated_at": "...",
  "run": {"id": 12, "agent": "claude", "branch": "fury/TASK-142-...", "state": "running", "lease_expires_at": "..."},
  "pull_requests": [{"number": 31, "title": "...", "url": "...", "state": "open", "group": "waiting_for_ci"}],
  "stalled": false
}
```

## Labels (shared by every repository)

{{.Labels}}

priority: {{.Priorities}} (default {{.DefaultPriority}}; listed highest first)
