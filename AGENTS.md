# AGENTS.md

Guidance for coding agents working on fury itself. For how to *use* fury
(the task CLI and the settings of a task repository), run `fury agent-guide`.

## What fury is

A Go CLI and Web UI that keep tasks as Markdown files in a Git repository
(`tasks/`, `done/`, `dismissed/`) and show open GitHub pull requests. One
shared `fury.yaml` in a task repository configures every code repository it
manages (`repos:`); do not add per-repository config. There is no database:
v2 dropped SQLite, and pull requests are fetched live, never stored on disk.

## Layout

```
cmd/fury            entry point; the only importer of internal/cli
internal/cli        cobra commands, output formatting
internal/server     HTTP API, server-sent events, serves the embedded SPA
internal/service    reads and writes the Markdown working tree, git, PRs
internal/config     fury.yaml, ~/.config/fury/config.yaml, repo detection
internal/query      the filter syntax shared by -q, the Web UI and views
internal/domain     core types and rules; no I/O, imports no internal package
internal/github     GitHub GraphQL client; a leaf, imports no internal package
internal/version    name, version (bumped by tagpr) and revision; a leaf
web/                React + Vite+ + Tailwind SPA, embedded by web/embed.go
web/src/{app,features,ui,lib}   app shell, feature folders, shared UI, helpers
web/mock            in-memory API for `pnpm dev:mock`
```

The dependency direction is enforced by depguard in `.golangci.yaml`:
`cmd/fury → cli → server / service → config / query → domain`.

## Commands

Tools come from `mise.toml` (`mise install` once per clone).

```sh
mise run build              # web build + bin/fury
mise run test               # go test ./...
mise run coverage           # Go coverage report (CI requires 100%)
mise run lint               # lint:go, lint:actions and lint:web, in parallel
mise run lint:go            # go mod tidy -diff and golangci-lint
mise run lint:actions       # arbitre, ghalint, zizmor
mise run lint:web           # pnpm lint, typecheck, fmt:check and knip
mise run test:web           # pnpm test
mise run coverage:web       # pnpm coverage
mise run check              # lint, coverage and coverage:web: run before pushing
cd web && pnpm test         # vp test (Vitest)
cd web && pnpm coverage     # vp test with coverage (CI requires 100%)
cd web && pnpm typecheck    # src (tsconfig.app.json), mock and vite.config.ts (tsconfig.node.json)
cd web && pnpm lint         # vp lint (Oxlint), type-aware, with type errors (config: lint in web/vite.config.ts)
cd web && pnpm knip         # unused files, exports and dependencies
cd web && pnpm fmt          # vp fmt (Oxfmt); pnpm fmt:check only checks
cd web && pnpm dev:mock     # Web UI against sample data, no fury needed
```

`go build` without a web build produces a binary whose `fury browser` serves
the API only.

## Rules

- **Coverage is 100% for both Go and the frontend.** Every change needs
  tests that cover each new statement; CI fails otherwise.
- Go tests live in `_test` packages (`testpackage` linter). To reach
  unexported code, add it to that package's `export_test.go` rather than
  writing internal tests. Use testify `assert` / `require`, never
  `t.Error` / `t.Fatal` (forbidigo).
- `//nolint` needs a specific linter and an explanation.
- Write a comment only to say why. Leave out anything the code already
  shows, such as what a function does or what a name means.
- GitHub Actions are pinned to commit SHAs with a version comment. After
  changing a `uses:` line, run `gh actions-lock --no-narrow` and commit
  `.github/workflows/actions.lock`. After changing a tool version in
  `mise.toml`, run `mise lock`.
- Keep `README.md` and `README.ja.md` in step when user-facing behavior
  changes.
- Do not edit `CHANGELOG.md` or version numbers; tagpr manages releases.
  Homebrew is handled by `ktsu2i/homebrew-tap`; do not add `brews` or
  `homebrew_casks` to `.goreleaser.yaml`.

## Git workflow

- One branch and one pull request per task. Never push to `main` and never
  merge a pull request; the maintainer merges.
- Other agent sessions may share this checkout. Do branch work in a
  `git worktree`, not `git checkout -b` in the main checkout.
- Commit messages follow Conventional Commits with a scope, in English,
  e.g. `feat(web): ...`, `fix(cli): ...`, `refactor(service): ...`.
- Pull request titles and descriptions are written in English.
- Run `mise run check` before pushing; `hk install` sets up
  the pre-commit hooks.
