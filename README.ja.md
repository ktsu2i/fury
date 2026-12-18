<h1 align="center">
  <img src="assets/logo.png" alt="fury logo" width="128">
  <br>fury
</h1>

<p align="center">
  <strong>AI Agent のためのタスクとプルリクエストのトラッカー</strong>
  <br>
  <br>
  <a href="#主な機能">主な機能</a>
  ·
  <a href="#インストール">インストール</a>
  ·
  <a href="#使い方">使い方</a>
  ·
  <a href="https://github.com/ktsu2i/fury/releases/latest">ダウンロード</a>
</p>

<p align="center">
  <a href="https://github.com/ktsu2i/fury/releases/latest"><img src="https://img.shields.io/github/v/release/ktsu2i/fury?style=for-the-badge&label=Release" alt="Latest release"></a>
  <a href="https://github.com/ktsu2i/fury/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/ktsu2i/fury/ci.yml?branch=main&style=for-the-badge&label=CI" alt="CI status"></a>
  <img src="https://img.shields.io/github/go-mod/go-version/ktsu2i/fury?style=for-the-badge&logo=go&label=Go" alt="Go version">
</p>

<p align="center"><a href="README.md">English</a> | <strong>日本語</strong></p>

Agent がタスクを見つけ、人がそれを仕分け、Agent が実装してプルリクエストを出します。その流れをすべて 1 つの SQLite データベース（`~/.fury/fury.db`）で管理します。

## 主な機能

- **CLI** — Agent と人のためのコマンドです。タスクの登録、検索、着手とプルリクエストの同期ができます。
- **Web UI** — `fury browser` で全体を見渡せます。Agent が見つけたタスクを Inbox でキーボードで仕分け、Agent の作業を Pull Requests で追えます。
- **Agent 向けの設計** — `fury agent-guide` が作業の流れを説明し、`fury task claim --next` が次のタスクを渡します。ほとんどのコマンドは `--json`、`--compact`、`--md` で出力できます。
- **プルリクエストの同期** — 紐づいたプルリクエストに合わせて、タスクが in-review や done に自動で進みます。
- **検索** — CLI と Web UI で同じクエリ構文を使えます。すべてのタスクを全文検索できます。
- **1 つのバイナリと 1 つのファイル** — CLI と Web UI は同じバイナリで、同じ SQLite データベースを使います。

## インストール

```sh
brew install ktsu2i/tap/fury
```

各 OS 向けのバイナリは [Releases](https://github.com/ktsu2i/fury/releases) にもあります。

`go install github.com/ktsu2i/fury/cmd/fury@latest` でも入りますが、このビルドには Web UI が含まれません（`fury browser` は API だけを提供し、その旨を表示します）。

プルリクエストの同期には GitHub の認証が必要です。fury はトークンを `gh auth token` から取るので、先に `gh auth login` を実行してください。

## 使い方

```sh
cd your-tasks-repo              # タスク管理用のリポジトリ（またはディレクトリ）
fury init                       # fury.yaml を作る。全リポジトリがこれを使う
fury browser                    # Web UI を開く（Ctrl+C で終了）
```

fury.yaml は 1 つで、すべてのリポジトリに適用されます。タスク管理用のリポジトリに置き、管理するリポジトリを `repos` に並べてください。コードのリポジトリの中では、fury はそのリポジトリを対象にします（`repos` に無くても、初めて使ったときに登録されます）。それ以外の場所（タスク管理用のリポジトリも含む）では全リポジトリが対象になり、`--repo owner/name` で 1 つに絞れます。

### タスク

```sh
fury task create "Show RSS dates in JST" --label type:bug --priority high
fury task list -q "status:inbox is:unseen"
fury task view TASK-142
fury task approve TASK-142 TASK-143                 # inbox → todo
fury task dismiss TASK-150 --note "works as intended" # → dismissed
fury task search refresh token --compact            # 全文検索（done と dismissed も含む）
```

### Agent

```sh
fury agent-guide                              # Agent 向けのガイド（Markdown）
fury task claim --next --agent claude --json  # 次の todo タスクを取る。なければ終了コード 2
fury task view TASK-142 --for-agent           # クラウドセッションに渡すプロンプト
fury run update TASK-142 --session-url https://… --extend 1h
fury run finish TASK-142
fury pr sync                                  # プルリクエストを取得し、タスクを in-review / done に進める
```

ブランチ名に `TASK-142` が含まれるか、本文かコミットに `Task-ID: TASK-142` の行があると、そのプルリクエストはタスクに紐づきます。

### クエリ構文

`fury task list -q` と Web UI のクエリバーで共通です。条件はすべて AND で結ばれ、先頭に `-` を付けると否定になります。

| 条件 | 意味 |
|---|---|
| `repo:blog` `repo:owner/name` | リポジトリ |
| `status:inbox` `status:todo,in-progress` | ステータス |
| `priority:high` | 優先度 |
| `type:bug` `area:auth` | ラベル |
| `created:today` `created:7d` `created:>2026-12-01` `updated:<3d` | 日付 |
| `is:unseen` `is:updated` `is:open` `is:closed` `is:stalled` | 状態 |
| `refresh` `"refresh token"` | 全文検索 |

## fury.yaml

```yaml
repos:                    # 管理するリポジトリ。owner/name（github.com）か git remote
  - ktsu2i/blog
  - ktsu2i/fury
labels:
  type:
    description: Kind of task
    single: true          # 1 つのタスクに 1 つの値だけ
    values:
      - name: bug
        description: Fix a defect
      - feature
priorities:
  values: [high, medium, low]   # 高い順
  default: medium
views:                          # Web UI のサイドバーに出す保存済みクエリ
  - name: Unseen inbox
    query: status:inbox is:unseen
pr_sync:
  interval: 3m                  # fury browser が同期する間隔（2m〜5m）
```

## 開発

Go、Node.js、pnpm とリンターは [mise](https://mise.jdx.dev) で、git hooks は [hk](https://hk.jdx.dev) で管理しています。

```sh
mise install
gh extension install github/gh-actions-lock
hk install
mise run build      # web/ と bin/fury をビルドする
mise run test
mise run coverage   # Go のテストと octocov のカバレッジレポート
mise run lint
mise run generate   # sqlc のコードと TypeScript の型を生成し直す
```

GitHub Actions はコミット SHA で固定し（`uses: actions/checkout@<sha> # v7.0.1`）、`.github/workflows/actions.lock` でロックしています。`uses:` の行を変えたら `gh actions-lock --no-narrow` を実行し、ロックファイルをコミットしてください。CI は arbitre、ghalint、zizmor でワークフローを検査し、ロックファイルを検証します。`mise.toml` のツールのバージョンを変えたら `mise lock` を実行してください。

CI は手書きの Go コードのすべての文がテストで通ることを求めます。octocov が `coverage.out` を `.octocov.yml` と照らし合わせ（sqlc が生成したコードは除外）、レポートをプルリクエストにコメントします。ローカルでは `octocov` はレポートを表示するだけです。データベースの失敗が必要なテストには `internal/dbtest` を使います。`dbtest.Exhaust` は操作が発行する SQL 文ごとに、その文を失敗させて操作を 1 回ずつ実行するので、データベースのエラー経路がすべて通ります。

Web UI を開発するときは、`fury browser --no-open` を起動したまま `cd web && pnpm dev` を実行します。Vite の開発サーバーが API へのリクエストをポート 4747 に転送します。

リリースには [tagpr](https://github.com/Songmu/tagpr) を使います。main に push するたびにリリース用のプルリクエストが更新されます。それをマージするとバージョンのタグが付き、GoReleaser が tagpr の作ったドラフトの GitHub Release にバイナリを上げて公開します。パッチより大きく上げるときは、プルリクエストに `tagpr:minor` か `tagpr:major` のラベルを付けてください。Homebrew の formula は [`ktsu2i/homebrew-tap`](https://github.com/ktsu2i/homebrew-tap) にあり、新しい GitHub Release を自動で取り込むので、fury 側にトークンは要りません。
