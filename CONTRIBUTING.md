# Contributing to fury

Bug fixes and small improvements are welcome. For a new feature or a change in behavior, open an [issue](https://github.com/ktsu2i/fury/issues) to discuss it before you start. fury keeps tasks as Markdown in Git and shows pull requests live from GitHub, so a change that adds a database, per-repository configuration, or stored pull requests may be declined. For architecture and repository conventions, see [AGENTS.md](AGENTS.md).

## Report a bug

Say what you were trying to do, what happened, and what you expected, with the output of `fury --version` and your OS. If the bug depends on your task repository, include the relevant part of `fury.yaml` and a task file with private details removed.

## Set up a checkout

You need Git, the [GitHub CLI](https://cli.github.com/) (`gh auth login`, for pull requests), and [mise](https://mise.jdx.dev/), which installs Go, Node.js, pnpm, and the other tools pinned in `mise.toml`.

```sh
git clone https://github.com/ktsu2i/fury.git
cd fury
mise install                 # Go, Node.js, pnpm, golangci-lint, hk, and workflow linters
hk install                   # pre-commit hook that formats and lints staged files
mise run build               # builds the Web UI and bin/fury
(cd web && pnpm dev:mock)    # Web UI against sample data, no fury needed
```

`go build ./cmd/fury` without the web build gives a binary whose `fury browser` serves the API only.

## Run the relevant checks

CI runs these, so run the ones for what you changed before opening a pull request. `mise run check` runs all of them except the workflow lock (`mise run lint` alone skips the tests).

| Change | Commands |
| --- | --- |
| Go code | `mise run test`, `mise run coverage` (100% coverage is required), `golangci-lint run ./...` |
| Web UI (`web/`) | `pnpm typecheck`, `pnpm lint`, `pnpm knip`, `pnpm fmt:check`, `pnpm coverage` (100% coverage is required) |
| Workflows in `.github/workflows` | `arbitre`, `ghalint run`, `zizmor .`; after changing a `uses:` line, `gh actions-lock --no-narrow` |
| Everything lint and format | `hk check --all`, or `hk fix --all` to apply fixes |

Run `pnpm` commands in `web/`. Go tests live in `_test` packages and use testify; see [AGENTS.md](AGENTS.md) for the details.

When user-facing behavior changes, update both `README.md` and `README.ja.md`.

## Commit messages and pull requests

- Work on a branch named `feat/...`, `fix/...`, `docs/...`, `chore/...`, or `refactor/...`.
- Write commit messages, pull request titles, and descriptions in English with [Conventional Commits](https://www.conventionalcommits.org/) and a scope (`feat(web):`, `fix(cli):`, `refactor(service):`).
- Keep a pull request focused on one change. Explain the problem, the resulting behavior, and how you checked it; add screenshots for Web UI changes.
- Do not edit the version or `CHANGELOG.md`. Releases are managed by [tagpr](https://github.com/Songmu/tagpr).
- Using AI to write code or a pull request is fine. Review it yourself before submitting, and say that AI contributed.

By contributing, you agree that your contributions are licensed under the [MIT License](LICENSE).
