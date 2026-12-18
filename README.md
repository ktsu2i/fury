<h1 align="center">
  <img src="assets/logo.png" alt="fury logo" width="128">
  <br>fury
</h1>

<p align="center">
  <strong>A task and pull request tracker for AI Agents.</strong>
  <br>
  <br>
  <a href="#features">Features</a>
  ·
  <a href="#install">Install</a>
  ·
  <a href="#usage">Usage</a>
  ·
  <a href="https://github.com/ktsu2i/fury/releases/latest">Download</a>
</p>

<p align="center">
  <a href="https://github.com/ktsu2i/fury/releases/latest"><img src="https://img.shields.io/github/v/release/ktsu2i/fury?style=for-the-badge&label=Release" alt="Latest release"></a>
  <a href="https://github.com/ktsu2i/fury/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/ktsu2i/fury/ci.yml?branch=main&style=for-the-badge&label=CI" alt="CI status"></a>
  <img src="https://img.shields.io/github/go-mod/go-version/ktsu2i/fury?style=for-the-badge&logo=go&label=Go" alt="Go version">
</p>

<p align="center"><strong>English</strong> | <a href="README.ja.md">日本語</a></p>

Agents find tasks, people triage them, and Agents implement them and open pull requests, all tracked in one SQLite database (`~/.fury/fury.db`).

## Features

- **CLI** — For Agents and people: file, search and claim tasks, and sync pull requests.
- **Web UI** — `fury browser` gives people the overview. Triage what Agents found in the Inbox with the keyboard, and keep track of their work in Pull Requests.
- **Built for Agents** — `fury agent-guide` explains the workflow, `fury task claim --next` hands out the next task, and most commands print `--json`, `--compact` or `--md` for them.
- **Pull request sync** — Linked pull requests move tasks to in-review and done on their own.
- **Search** — One query syntax for the CLI and the Web UI, with full-text search over every task.
- **One binary, one file** — The CLI and the Web UI are the same binary and share one SQLite database.

## Install

```sh
brew install ktsu2i/tap/fury
```

Binaries for each OS are also on [Releases](https://github.com/ktsu2i/fury/releases).

`go install github.com/ktsu2i/fury/cmd/fury@latest` works too, but that build has no Web UI (`fury browser` serves the API only and says so).

Syncing pull requests needs GitHub authentication. fury takes the token from `gh auth token`, so run `gh auth login` first.

## Usage

```sh
cd your-tasks-repo              # a repository (or directory) for managing tasks
fury init                       # create fury.yaml there; every repository uses it
fury browser                    # open the Web UI (Ctrl+C to stop)
```

One fury.yaml configures every repository. Keep it in a repository for task management and list the repositories to manage under `repos`. Inside a code repository, fury acts on that repository (it is registered on first use, listed or not); elsewhere, including the task repository, commands cover every repository and `--repo owner/name` picks one.

### Tasks

```sh
fury task create "Show RSS dates in JST" --label type:bug --priority high
fury task list -q "status:inbox is:unseen"
fury task view TASK-142
fury task approve TASK-142 TASK-143                 # inbox → todo
fury task dismiss TASK-150 --note "works as intended" # → dismissed
fury task search refresh token --compact            # full-text search, done and dismissed included
```

### Agents

```sh
fury agent-guide                              # the guide for Agents (Markdown)
fury task claim --next --agent claude --json  # take the next todo task; exit code 2 if there is none
fury task view TASK-142 --for-agent           # the prompt for a cloud session
fury run update TASK-142 --session-url https://… --extend 1h
fury run finish TASK-142
fury pr sync                                  # fetch pull requests and move tasks to in-review / done
```

A pull request is linked to a task when its branch name contains `TASK-142`, or its body or a commit has a `Task-ID: TASK-142` line.

### Query syntax

Shared by `fury task list -q` and the Web UI's query bar. Terms are ANDed; a leading `-` negates a term.

| Term | Meaning |
|---|---|
| `repo:blog` `repo:owner/name` | repository |
| `status:inbox` `status:todo,in-progress` | status |
| `priority:high` | priority |
| `type:bug` `area:auth` | label |
| `created:today` `created:7d` `created:>2026-12-01` `updated:<3d` | dates |
| `is:unseen` `is:updated` `is:open` `is:closed` `is:stalled` | state |
| `refresh` `"refresh token"` | full-text search |

## fury.yaml

```yaml
repos:                    # repositories to manage: owner/name (github.com) or a git remote
  - ktsu2i/blog
  - ktsu2i/fury
labels:
  type:
    description: Kind of task
    single: true          # one value per task
    values:
      - name: bug
        description: Fix a defect
      - feature
priorities:
  values: [high, medium, low]   # highest first
  default: medium
views:                          # saved queries in the Web UI sidebar
  - name: Unseen inbox
    query: status:inbox is:unseen
pr_sync:
  interval: 3m                  # how often fury browser syncs (2m to 5m)
```

## Development

Go, Node.js, pnpm and the linters are managed with [mise](https://mise.jdx.dev), and git hooks with [hk](https://hk.jdx.dev).

```sh
mise install
gh extension install github/gh-actions-lock
hk install
mise run build      # build web/ and bin/fury
mise run test
mise run coverage   # Go tests and the octocov coverage report
mise run lint
mise run generate   # regenerate sqlc code and TypeScript types
```

GitHub Actions are pinned to commit SHAs (`uses: actions/checkout@<sha> # v7.0.1`) and locked in `.github/workflows/actions.lock`. After changing a `uses:` line, run `gh actions-lock --no-narrow` and commit the lock file. CI lints the workflows with arbitre, ghalint and zizmor and verifies the lock file. After changing a tool version in `mise.toml`, run `mise lock`.

CI requires every statement of handwritten Go code to be covered: octocov checks `coverage.out` against `.octocov.yml` (generated sqlc code is left out) and comments the report on the pull request. Locally `octocov` only prints the report. Tests that need a database failure use `internal/dbtest`: `dbtest.Exhaust` runs an operation once per SQL statement it makes, failing that statement, so every database error path runs.

To work on the Web UI, keep `fury browser --no-open` running and run `cd web && pnpm dev`; the Vite dev server forwards API requests to port 4747.

Releases use [tagpr](https://github.com/Songmu/tagpr): every push to main updates a release pull request. Merging it tags the version, and GoReleaser uploads the binaries to the draft GitHub Release that tagpr made and publishes it. Label the pull request `tagpr:minor` or `tagpr:major` to bump more than the patch version. The Homebrew formula lives in [`ktsu2i/homebrew-tap`](https://github.com/ktsu2i/homebrew-tap), which picks up new GitHub Releases on its own, so fury needs no token for it.
