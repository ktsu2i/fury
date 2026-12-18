<h1 align="center">
  <img src="assets/logo.png" alt="fury logo" width="128">
  <br>fury
</h1>

<p align="center">
  <strong>Markdown tasks in Git and an independent pull request inbox.</strong>
  <br>
  <br>
  <a href="#features">Features</a>
  ·
  <a href="#install">Install</a>
  ·
  <a href="#usage">Usage</a>
  ·
  <a href="#web-ui">Web UI</a>
  ·
  <a href="https://github.com/ktsu2i/fury/releases/latest">Download</a>
</p>

<p align="center">
  <a href="https://github.com/ktsu2i/fury/releases/latest"><img src="https://img.shields.io/github/v/release/ktsu2i/fury?style=for-the-badge&label=Release" alt="Latest release"></a>
  <a href="https://github.com/ktsu2i/fury/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/ktsu2i/fury/ci.yml?branch=main&style=for-the-badge&label=CI" alt="CI status"></a>
  <img src="https://img.shields.io/github/go-mod/go-version/ktsu2i/fury?style=for-the-badge&logo=go&label=Go" alt="Go version">
</p>

<p align="center"><strong>English</strong> | <a href="README.ja.md">日本語</a></p>

## Features

fury stores each task as a Markdown file in a local Git repository. Use the CLI, Web UI or your editor to work on the same files. Creating, searching and updating tasks works offline without a GitHub account.

**Breaking change in v0.2.0**　fury no longer uses SQLite and leaves any existing `~/.fury/fury.db` untouched. There is no import or migration. Tasks change status only on request. Opening or merging a PR has no effect on them.

## Install

```sh
brew install ktsu2i/tap/fury
```

Binaries for each OS are also on [Releases](https://github.com/ktsu2i/fury/releases).

`go install github.com/ktsu2i/fury/cmd/fury@latest` works too, but that build has no Web UI (`fury browser` serves the API only and says so).

Showing pull requests needs GitHub authentication. fury takes the token from `gh auth token`, so run `gh auth login` first.

## Usage

```sh
cd your-tasks-repo
fury init
fury task create "Refresh token validation" --repo owner/app --label type:bug
fury task edit TASK-1 --status todo
fury task list --all-repos -q 'status:todo "refresh token"' --json
fury task edit TASK-1 --status in-progress
fury task append TASK-1 "See src/auth.ts"
fury task view TASK-1
fury task edit TASK-1 --status done
fury doctor
fury browser --no-open
```

Run `fury init` in an existing local Git repository. It creates the task folders and shared `fury.yaml`, then records the root as `dir` in `~/.config/fury/config.yaml`. Set `FURY_DIR` to override this path. Inside a code repository, fury detects the remote. Select another project with `--repo owner/name` or list across projects with `--all-repos`.

### Tasks and search

- New tasks start in inbox or todo. Use `--file task.md` with a YAML title or a leading heading, `--stdin` for Markdown or JSON, or `--body-file -` to pipe a body or note.
- Set inbox, todo, in-progress, in-review, done or dismissed with `task edit --status`. Review is optional. Only status changes accept several IDs, as in `fury task edit TASK-1 TASK-2 --status todo`.
- `task list -q` and saved views use the same query syntax. Words combine with AND, quotes match phrases and a leading minus excludes a term. Try `updated:<3d -type:bug`. Add `is:open,closed` to include done and dismissed. Use `--any` to match any positive word and `--file src/auth.ts` to filter bodies and notes by path.

## Web UI

`fury browser` serves the Web UI on `127.0.0.1:4747` (change it with `--port`) and opens it. Run inside a code repository, it opens that repository; elsewhere it shows every repository in `repos`. If fury already serves the port, it just opens the page. It picks up edits made by the CLI or an editor on its own.

- **Inbox** lists new tasks by day. Select them with Space and triage them together; U undoes the last batch. Undo history is local to each worktree and actor, and the affected status, priority or labels must still match.
- **Tasks** lists every task outside the Inbox, grouped by status. Fold any group; Done and Dismissed start folded.
- **Views** in the sidebar are the saved queries from `fury.yaml`. Opening one fills in the filter dropdowns.
- **Pull Requests** lists open pull requests (see [Pull requests](#pull-requests)).

Above each list, dropdowns filter by repository, status, priority and label group. The sidebar search matches plain words in titles, bodies and notes; filter syntax typed there is searched for as text.

| Key | Action |
| --- | --- |
| `/` | Focus the search |
| `J` / `K` or `↓` / `↑` | Move |
| `Space` | Select (Inbox) |
| `Esc` | Clear the selection |
| `1`–`6` | Set inbox, todo, in-progress, in-review, done or dismissed |
| `A` / `X` | Accept to todo / dismiss |
| `U` | Undo the last triage batch |

## Configuration

### Git and shared settings

Edit `repos`, `labels`, `priorities` and `views` in `fury.yaml`. Restart the browser server after configuration changes. See `fury label list` and `fury agent-guide` for the current settings.

`git.auto_commit` defaults to false. Set it to true for local commits containing just the affected files. Leave it off and commit with Git if you need signatures or commit hooks. Synchronize remotes manually.

Active tasks live in `tasks/`. Completed and dismissed tasks move to `done/` and `dismissed/`. New IDs use the largest number across all three folders plus one. Different clones and worktrees can allocate the same number. Keep both versions, renumber one filename and its YAML id, then run `fury doctor` after integrating changes.

## Pull requests

The Web UI's Pull Requests page lists the open pull requests (drafts and those queued to merge included) of the GitHub repositories in `repos`, grouped by what they need next. `fury browser` fetches them from GitHub when the page opens and every few minutes while it stays open; results are reused for a minute, and **Refresh from GitHub** fetches anew. Nothing is stored on disk. The CLI has no pull request commands: use `gh pr list` or `gh pr status`.

## Development

Go, Node.js, pnpm and the linters are managed with [mise](https://mise.jdx.dev), and git hooks with [hk](https://hk.jdx.dev). Coding agents should read [AGENTS.md](AGENTS.md) for the layout and rules. Go and frontend coverage must both stay at 100%.

```sh
mise install
gh extension install github/gh-actions-lock
hk install
mise run build      # build web/ and bin/fury
mise run test
mise run coverage   # Go tests and the octocov coverage report
mise run lint
(cd web && pnpm coverage && pnpm typecheck)
(cd web && pnpm lint && pnpm fmt:check && pnpm knip)   # oxlint, oxfmt and knip
```

GitHub Actions are pinned to commit SHAs (`uses: actions/checkout@<sha> # v7.0.1`) and locked in `.github/workflows/actions.lock`. After changing a `uses:` line, run `gh actions-lock --no-narrow` and commit the lock file. CI lints the workflows with arbitre, ghalint and zizmor and verifies the lock file. After changing a tool version in `mise.toml`, run `mise lock`.

To work on the Web UI, keep `fury browser --no-open` running and run `cd web && pnpm dev`; the Vite dev server forwards API requests to port 4747. To work without fury, run `pnpm dev:mock` instead: the dev server answers the API from sample tasks and PRs in memory, and edits last until it restarts.

Releases use [tagpr](https://github.com/Songmu/tagpr): every push to main updates a release pull request. Merging it tags the version, and GoReleaser uploads the binaries to the draft GitHub Release that tagpr made and publishes it. Label the pull request `tagpr:minor` or `tagpr:major` to bump more than the patch version. The Homebrew formula lives in [`ktsu2i/homebrew-tap`](https://github.com/ktsu2i/homebrew-tap), which picks up new GitHub Releases on its own, so fury needs no token for it.
