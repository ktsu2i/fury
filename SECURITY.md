# Security policy

## Reporting a vulnerability

Please do not open a public issue for a suspected vulnerability.

Report it privately through [GitHub's private reporting form](https://github.com/ktsu2i/fury/security/advisories/new) (the **Security** tab, then **Report a vulnerability**). Include the output of `fury --version`, your OS, and the steps to reproduce. If the problem needs a crafted task file or `fury.yaml`, attach a minimal one you made yourself.

## What is in scope

fury reads Markdown task files and `fury.yaml` from a Git repository, which may come from other people, and uses your GitHub token from `GH_TOKEN`, `GITHUB_TOKEN` or `gh auth token`. Reports like these are in scope:

- A web page other than the fury Web UI can read or change your tasks through `fury browser`, or reach it from another machine. The server is meant to listen on 127.0.0.1 only and to refuse other hosts and origins.
- Content in a task file, `fury.yaml`, or a pull request runs scripts in the Web UI.
- fury reads or writes files outside the task repository, or runs commands other than `git`, `gh`, and the system command that opens the Web UI in your browser.
- fury sends your GitHub token anywhere other than GitHub, or writes it to disk or logs.

Commands you run yourself in a task repository, such as Git hooks, are outside fury's control.
