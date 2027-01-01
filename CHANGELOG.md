# Changelog

## [v0.6.4](https://github.com/ktsu2i/fury/compare/v0.6.3...v0.6.4) - 2027-01-01

- chore(web): harden pnpm against supply-chain attacks by @ktsu2i in https://github.com/ktsu2i/fury/pull/127
- chore(deps): update Go and web dependencies by @ktsu2i in https://github.com/ktsu2i/fury/pull/129

## [v0.6.3](https://github.com/ktsu2i/fury/compare/v0.6.2...v0.6.3) - 2026-12-24

- feat(web): select the next task when one leaves the list by @ktsu2i in https://github.com/ktsu2i/fury/pull/124
- chore(mise): drop ghalint in favor of arbitre by @ktsu2i in https://github.com/ktsu2i/fury/pull/126

## [v0.6.2](https://github.com/ktsu2i/fury/compare/v0.6.1...v0.6.2) - 2026-12-24

- perf: show status changes at once and speed up bulk edits by @ktsu2i in https://github.com/ktsu2i/fury/pull/122

## [v0.6.1](https://github.com/ktsu2i/fury/compare/v0.6.0...v0.6.1) - 2026-12-22

- docs(agents): drop the git worktree rule by @ktsu2i in https://github.com/ktsu2i/fury/pull/118
- perf: speed up accepting tasks in large repositories by @ktsu2i in https://github.com/ktsu2i/fury/pull/120
- feat(web): open the current pull request on GitHub with o by @ktsu2i in https://github.com/ktsu2i/fury/pull/121

## [v0.6.0](https://github.com/ktsu2i/fury/compare/v0.5.0...v0.6.0) - 2026-12-21

- feat(web): sort the pull request list by @ktsu2i in https://github.com/ktsu2i/fury/pull/114
- perf(web): stop repeating reads on every status change by @ktsu2i in https://github.com/ktsu2i/fury/pull/116
- perf(service): reuse parsed task files across scans by @ktsu2i in https://github.com/ktsu2i/fury/pull/117

## [v0.5.0](https://github.com/ktsu2i/fury/compare/v0.4.1...v0.5.0) - 2026-12-20

- refactor: move the version into internal/version by @ktsu2i in https://github.com/ktsu2i/fury/pull/83
- fix(github): cache the GitHub token only on success by @ktsu2i in https://github.com/ktsu2i/fury/pull/85
- fix(server): return 422 for invalid input and keep 409 for conflicts by @ktsu2i in https://github.com/ktsu2i/fury/pull/86
- fix(service): list readable tasks when some files are broken by @ktsu2i in https://github.com/ktsu2i/fury/pull/87
- ci: drop the web/package.json existence check by @ktsu2i in https://github.com/ktsu2i/fury/pull/88
- chore(lint): drop SQLite-era leftovers from golangci config by @ktsu2i in https://github.com/ktsu2i/fury/pull/89
- chore(mise): lint the Web UI in mise run lint and add a check task by @ktsu2i in https://github.com/ktsu2i/fury/pull/90
- refactor(server): drop the unreachable [::1] host comparison by @ktsu2i in https://github.com/ktsu2i/fury/pull/91
- fix(web): toggle checklist items by source line by @ktsu2i in https://github.com/ktsu2i/fury/pull/92
- fix(cli): normalize --repo in task view and edit by @ktsu2i in https://github.com/ktsu2i/fury/pull/93
- fix(cli): show statuses as in-progress by @ktsu2i in https://github.com/ktsu2i/fury/pull/94
- refactor: remove code only tests used by @ktsu2i in https://github.com/ktsu2i/fury/pull/95
- fix(service): reload fury.yaml without restarting the server by @ktsu2i in https://github.com/ktsu2i/fury/pull/96
- fix(service): cap undo history at 100 entries by @ktsu2i in https://github.com/ktsu2i/fury/pull/97
- ci: check go mod tidy in CI instead of running it at release by @ktsu2i in https://github.com/ktsu2i/fury/pull/101
- fix(release): include LICENSE in release archives by @ktsu2i in https://github.com/ktsu2i/fury/pull/100
- fix(web): save task edits over external changes by @ktsu2i in https://github.com/ktsu2i/fury/pull/102
- fix(query): keep the open-only filter for negated status terms by @ktsu2i in https://github.com/ktsu2i/fury/pull/99
- fix(config): reject label groups named after query keys by @ktsu2i in https://github.com/ktsu2i/fury/pull/98
- docs: document GH_TOKEN/GITHUB_TOKEN precedence and drop "synced" wording by @ktsu2i in https://github.com/ktsu2i/fury/pull/103
- fix(server): limit images to GitHub hosts with a Content-Security-Policy by @ktsu2i in https://github.com/ktsu2i/fury/pull/104
- fix(web): count sidebar tasks and PRs in the filtered repository by @ktsu2i in https://github.com/ktsu2i/fury/pull/105
- feat(cli): serve fury browser on localhost by @ktsu2i in https://github.com/ktsu2i/fury/pull/106
- fix(web): match the mock API to fury's filters by @ktsu2i in https://github.com/ktsu2i/fury/pull/107
- feat(service): leave the git email out of note headings by @ktsu2i in https://github.com/ktsu2i/fury/pull/108
- feat(web): undo status changes from a toast instead of a stored history by @ktsu2i in https://github.com/ktsu2i/fury/pull/109
- feat(web): move through pull requests with j/k and the arrow keys by @ktsu2i in https://github.com/ktsu2i/fury/pull/110
- feat(web): toggle details with Space and select with Shift+Space by @ktsu2i in https://github.com/ktsu2i/fury/pull/111
- fix(cli): listen on 127.0.0.1 and open localhost in fury browser by @ktsu2i in https://github.com/ktsu2i/fury/pull/112
- perf(server): leave bodies and notes out of task lists by @ktsu2i in https://github.com/ktsu2i/fury/pull/113

## [v0.4.1](https://github.com/ktsu2i/fury/compare/v0.4.0...v0.4.1) - 2026-12-19

- feat(web): show a task's whole repository name, wrapping when long by @ktsu2i in https://github.com/ktsu2i/fury/pull/75
- docs: replace the README screenshot with realistic sample data by @ktsu2i in https://github.com/ktsu2i/fury/pull/77
- feat(web): show the repository on the left of task and PR rows by @ktsu2i in https://github.com/ktsu2i/fury/pull/78
- docs: update the README screenshot to the new repository column by @ktsu2i in https://github.com/ktsu2i/fury/pull/79
- chore: remove the logo and the sidebar name by @ktsu2i in https://github.com/ktsu2i/fury/pull/80
- docs: update the README screenshot to the new sidebar by @ktsu2i in https://github.com/ktsu2i/fury/pull/81
- feat(web): show the PR description in the detail pane by @ktsu2i in https://github.com/ktsu2i/fury/pull/82

## [v0.4.0](https://github.com/ktsu2i/fury/compare/v0.3.0...v0.4.0) - 2026-12-19

- feat(web): toggle the task detail pane and wrap long titles by @ktsu2i in https://github.com/ktsu2i/fury/pull/43
- feat(query): match free-text words against task numbers by @ktsu2i in https://github.com/ktsu2i/fury/pull/45
- feat(web): sort task lists by a chosen field by @ktsu2i in https://github.com/ktsu2i/fury/pull/46
- fix(web): add file extensions to config imports for Vite's native loader by @ktsu2i in https://github.com/ktsu2i/fury/pull/47
- feat(cli): show a richer startup and shutdown log in fury browser by @ktsu2i in https://github.com/ktsu2i/fury/pull/48
- refactor: remove comments that restate the code by @ktsu2i in https://github.com/ktsu2i/fury/pull/49
- docs: limit code comments to explaining why by @ktsu2i in https://github.com/ktsu2i/fury/pull/50
- refactor: keep only comments that explain why by @ktsu2i in https://github.com/ktsu2i/fury/pull/51
- refactor: drop package doc comments by @ktsu2i in https://github.com/ktsu2i/fury/pull/52
- docs(cli): print the query syntax in fury agent-guide by @ktsu2i in https://github.com/ktsu2i/fury/pull/53
- feat(web): open the task detail pane from a row and soften the focus ring by @ktsu2i in https://github.com/ktsu2i/fury/pull/54
- feat(web): open the task editor with E and show the key on the Edit button by @ktsu2i in https://github.com/ktsu2i/fury/pull/55
- style(web): match every focus ring to the search box by @ktsu2i in https://github.com/ktsu2i/fury/pull/56
- feat(web): submit the task editor and note form with Cmd/Ctrl+Enter by @ktsu2i in https://github.com/ktsu2i/fury/pull/57
- feat(web): add light and dark themes by @ktsu2i in https://github.com/ktsu2i/fury/pull/58
- style(web): enlarge text and labels by about 1px by @ktsu2i in https://github.com/ktsu2i/fury/pull/59
- style(web): use GitHub's colors for pull request groups by @ktsu2i in https://github.com/ktsu2i/fury/pull/60
- refactor(web): order pull request groups by lifecycle and rename them by @ktsu2i in https://github.com/ktsu2i/fury/pull/61
- test(web): add mock data for more edge cases by @ktsu2i in https://github.com/ktsu2i/fury/pull/62
- style: match pull request group headings to task status headings by @ktsu2i in https://github.com/ktsu2i/fury/pull/63
- feat(web): label conflicting pull requests in the list by @ktsu2i in https://github.com/ktsu2i/fury/pull/64
- feat(web): let the pull request detail pane be shown and hidden by @ktsu2i in https://github.com/ktsu2i/fury/pull/65
- feat(web): stack a task row's labels once there are three or more by @ktsu2i in https://github.com/ktsu2i/fury/pull/66
- fix(web): keep a task row's relative time on one line by @ktsu2i in https://github.com/ktsu2i/fury/pull/68
- feat(web): show a pull request's whole repository name, wrapping when long by @ktsu2i in https://github.com/ktsu2i/fury/pull/67
- feat(web): keep the page, filters and search in the URL by @ktsu2i in https://github.com/ktsu2i/fury/pull/69
- build(web): run the frontend tooling on Bun instead of Node.js and pnpm by @ktsu2i in https://github.com/ktsu2i/fury/pull/70
- revert(web): go back to Node.js and pnpm for the frontend tooling by @ktsu2i in https://github.com/ktsu2i/fury/pull/71
- build(web): update Node.js to 26.15.1 by @ktsu2i in https://github.com/ktsu2i/fury/pull/72
- build(web): move the frontend tooling to Vite+ by @ktsu2i in https://github.com/ktsu2i/fury/pull/73
- ci: install Node.js and pnpm from mise.toml by @ktsu2i in https://github.com/ktsu2i/fury/pull/74

## [v0.3.0](https://github.com/ktsu2i/fury/compare/v0.2.2...v0.3.0) - 2026-12-19

- docs: add MIT license, contributing guide and security policy by @ktsu2i in https://github.com/ktsu2i/fury/pull/37
- refactor(service): read task front matter with goccy/go-yaml by @ktsu2i in https://github.com/ktsu2i/fury/pull/39
- fix(service): sign auto-commits and record reflog entries by @ktsu2i in https://github.com/ktsu2i/fury/pull/41
- feat(service): show only open pull requests assigned to the user by @ktsu2i in https://github.com/ktsu2i/fury/pull/42
- fix(service): run the post-commit hook after auto-commits by @ktsu2i in https://github.com/ktsu2i/fury/pull/40

## [v0.2.2](https://github.com/ktsu2i/fury/compare/v0.2.1...v0.2.2) - 2026-12-18

- docs: add AGENTS.md for coding agents by @ktsu2i in https://github.com/ktsu2i/fury/pull/28
- chore(web): add oxlint and oxfmt by @ktsu2i in https://github.com/ktsu2i/fury/pull/30
- chore(web): add type-aware oxlint and knip by @ktsu2i in https://github.com/ktsu2i/fury/pull/31
- chore(web): pin frontend dependencies to exact versions by @ktsu2i in https://github.com/ktsu2i/fury/pull/32
- fix(server): end event streams when fury browser shuts down by @ktsu2i in https://github.com/ktsu2i/fury/pull/33
- docs: trim the README to the CLI and fury.yaml by @ktsu2i in https://github.com/ktsu2i/fury/pull/34
- chore(deps): bump Go to 1.27.5 by @ktsu2i in https://github.com/ktsu2i/fury/pull/36

## [v0.2.1](https://github.com/ktsu2i/fury/compare/v0.2.0...v0.2.1) - 2026-12-18

- feat(web): restyle the Web UI after the design mock by @ktsu2i in https://github.com/ktsu2i/fury/pull/16
- feat(web): order the sidebar Inbox, Tasks, Pull Requests by @ktsu2i in https://github.com/ktsu2i/fury/pull/18
- feat(web): filter lists by repository from above them by @ktsu2i in https://github.com/ktsu2i/fury/pull/20
- feat(web): add a mock API mode for the dev server by @ktsu2i in https://github.com/ktsu2i/fury/pull/21
- feat(web): filter tasks with dropdowns, search plain words from the sidebar by @ktsu2i in https://github.com/ktsu2i/fury/pull/22
- feat(web): leave inbox tasks out of Tasks and fold any status group by @ktsu2i in https://github.com/ktsu2i/fury/pull/23
- feat(web): show a saved view's terms in the filter dropdowns by @ktsu2i in https://github.com/ktsu2i/fury/pull/24
- feat(web): show open PRs live from GitHub, drop the PR cache and CLI by @ktsu2i in https://github.com/ktsu2i/fury/pull/25
- refactor(web): split the frontend by feature by @ktsu2i in https://github.com/ktsu2i/fury/pull/26
- fix(web): tidy the sidebar search box focus ring by @ktsu2i in https://github.com/ktsu2i/fury/pull/27

## [v0.2.0](https://github.com/ktsu2i/fury/compare/v0.1.1...v0.2.0) - 2026-12-18

- ci: trigger the Homebrew tap update after a release by @ktsu2i in https://github.com/ktsu2i/fury/pull/12
- feat: share one fury.yaml across every repository by @ktsu2i in https://github.com/ktsu2i/fury/pull/14
- feat: manage Markdown tasks in Git and track pull requests independently by @ktsu2i in https://github.com/ktsu2i/fury/pull/15

## [v0.1.1](https://github.com/ktsu2i/fury/compare/v0.1.0...v0.1.1) - 2026-12-18

- Stop tracking the built fury binary by @ktsu2i in https://github.com/ktsu2i/fury/pull/3
- Lint GitHub Actions workflows with arbitre by @ktsu2i in https://github.com/ktsu2i/fury/pull/4
- Lint and lock GitHub Actions with arbitre, ghalint and zizmor by @ktsu2i in https://github.com/ktsu2i/fury/pull/5
- Test the web frontend to 100% coverage by @ktsu2i in https://github.com/ktsu2i/fury/pull/6
- Test the Go code to 100% coverage by @ktsu2i in https://github.com/ktsu2i/fury/pull/7
- Use testify in the Go tests by @ktsu2i in https://github.com/ktsu2i/fury/pull/8
- Enable the golangci-lint linters glint uses by @ktsu2i in https://github.com/ktsu2i/fury/pull/10
- docs: add the logo and a Japanese README by @ktsu2i in https://github.com/ktsu2i/fury/pull/11

## [v0.1.0](https://github.com/ktsu2i/fury/commits/v0.1.0) - 2026-12-18
