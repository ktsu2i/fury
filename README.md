<h1 align="center">
  <img src="assets/logo.png" alt="fury logo" width="128">
  <br>fury
</h1>

<p align="center">
  <strong>A tool for humans and AI agents to manage tasks and pull requests across repositories</strong>
  <br>
  <br>
  <a href="#install">Install</a>
  ·
  <a href="#usage">Usage</a>
  ·
  <a href="#furyyaml">fury.yaml</a>
  ·
  <a href="https://github.com/ktsu2i/fury/releases/latest">Download</a>
</p>

<p align="center">
  <a href="https://github.com/ktsu2i/fury/releases/latest"><img src="https://img.shields.io/github/v/release/ktsu2i/fury?style=for-the-badge&label=Release" alt="Latest release"></a>
  <a href="https://github.com/ktsu2i/fury/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/ktsu2i/fury/ci.yml?branch=main&style=for-the-badge&label=CI" alt="CI status"></a>
  <img src="https://img.shields.io/github/go-mod/go-version/ktsu2i/fury?style=for-the-badge&logo=go&label=Go" alt="Go version">
  <a href="LICENSE"><img src="https://img.shields.io/github/license/ktsu2i/fury?style=for-the-badge&label=License" alt="MIT License"></a>
</p>

<p align="center"><strong>English</strong> | <a href="README.ja.md">日本語</a></p>

<p align="center"><img src="assets/screenshot.png" alt="fury Web UI"></p>

Tasks are Markdown files in one Git repository. Pull requests are fetched from GitHub and shown in the Web UI.

## Install

```sh
brew install ktsu2i/tap/fury
```

Pull requests are fetched with the token from `gh auth token`; run `gh auth login` first.

## Usage

```sh
fury init                                      # use the current Git repository for tasks
fury task create "Fix login" --label type:bug  # create a task
fury task list -q 'status:todo -type:docs'     # search open tasks
fury task list --repo owner/app                # tasks of another repository
fury task list --all-repos                     # tasks of every repository
fury task view TASK-1                          # show a task and its notes
fury task edit TASK-1 --status in-progress     # edit a task or change its status
fury task append TASK-1 "See src/auth.ts"      # add a note
fury label list                                # show the labels from fury.yaml
fury doctor                                    # check IDs, paths and front matter
fury browser                                   # open the Web UI
fury agent-guide                               # print the CLI and settings for coding agents
```

Task statuses are inbox, todo, in-progress, in-review, done and dismissed.

## fury.yaml

`fury init` creates `fury.yaml` at the root of the task repository. It configures every repository fury manages.

```yaml
git:
  auto_commit: false           # true commits each change to the affected files
repos:                         # repositories to manage
  - owner/app
labels:                        # labels are written group:value, e.g. type:bug
  type:
    single: true               # at most one value per task
    values:
      - name: bug
      - name: feature
priorities:
  values: [high, medium, low]  # highest first
  default: medium
views:                         # saved queries in the Web UI sidebar
  - name: High priority
    query: priority:high
template: |                    # body for a new task created without one
  ## Acceptance criteria
```

With `auto_commit: true`, each fury commit runs the repository's `post-commit` hook (Git 2.36 or later). Its output goes to stderr, and its failure does not undo the commit. Other hooks such as `pre-commit` and `commit-msg` do not run.

Restart `fury browser` after editing it.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). To report a vulnerability, see [SECURITY.md](SECURITY.md).

## License

fury is licensed under the [MIT License](LICENSE).
