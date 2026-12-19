<h1 align="center">
  <img src="assets/logo.png" alt="fury logo" width="128">
  <br>fury
</h1>

<p align="center">
  <strong>人と AI エージェントが、複数リポジトリのタスクと PR を管理するためのツール</strong>
  <br>
  <br>
  <a href="#インストール">インストール</a>
  ·
  <a href="#使い方">使い方</a>
  ·
  <a href="#furyyaml">fury.yaml</a>
  ·
  <a href="https://github.com/ktsu2i/fury/releases/latest">ダウンロード</a>
</p>

<p align="center">
  <a href="https://github.com/ktsu2i/fury/releases/latest"><img src="https://img.shields.io/github/v/release/ktsu2i/fury?style=for-the-badge&label=Release" alt="Latest release"></a>
  <a href="https://github.com/ktsu2i/fury/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/ktsu2i/fury/ci.yml?branch=main&style=for-the-badge&label=CI" alt="CI status"></a>
  <img src="https://img.shields.io/github/go-mod/go-version/ktsu2i/fury?style=for-the-badge&logo=go&label=Go" alt="Go version">
  <a href="LICENSE"><img src="https://img.shields.io/github/license/ktsu2i/fury?style=for-the-badge&label=License" alt="MIT License"></a>
</p>

<p align="center"><a href="README.md">English</a> | <strong>日本語</strong></p>

<p align="center"><img src="assets/screenshot.png" alt="fury Web UI"></p>

タスクは Markdown ファイルとして 1 つの Git リポジトリに保存し、PR は GitHub から取得して Web UI に表示します。

## インストール

```sh
brew install ktsu2i/tap/fury
```

プルリクエストは `gh auth token` のトークンで取得します。先に `gh auth login` を実行してください。

## 使い方

```sh
fury init                                      # 今の Git リポジトリをタスクの保存先にする
fury task create "Fix login" --label type:bug  # タスクを作成
fury task list -q 'status:todo -type:docs'     # open なタスクを検索
fury task list --repo owner/app                # 別のリポジトリのタスク
fury task list --all-repos                     # 全リポジトリのタスク
fury task view TASK-1                          # タスクとノートを表示
fury task edit TASK-1 --status in-progress     # タスクの編集や状態の変更
fury task append TASK-1 "See src/auth.ts"      # ノートを追記
fury label list                                # fury.yaml のラベルを表示
fury doctor                                    # ID、パス、front matter を検査
fury browser                                   # Web UI を開く
fury agent-guide                               # コーディングエージェント向けに CLI と設定を出力
```

タスクのステータスは inbox、todo、in-progress、in-review、done、dismissed です。

## fury.yaml

`fury init` がタスク用リポジトリの直下に `fury.yaml` を作ります。fury が管理するすべてのリポジトリの設定をここに書きます。

```yaml
git:
  auto_commit: false           # true にすると変更ごとに対象ファイルをコミット
repos:                         # 管理するリポジトリ
  - owner/app
labels:                        # ラベルは group:value で書く（例: type:bug）
  type:
    single: true               # 1 タスクに 1 つまで
    values:
      - name: bug
      - name: feature
priorities:
  values: [high, medium, low]  # 高い順
  default: medium
views:                         # Web UI のサイドバーに出す保存済みクエリ
  - name: High priority
    query: priority:high
template: |                    # 本文なしで作ったタスクの本文
  ## Acceptance criteria
```

`auto_commit: true` のとき、fury はコミットのたびにリポジトリの `post-commit` フックを実行します（Git 2.36 以降）。フックの出力は stderr に出ます。フックが失敗してもコミットは取り消されません。`pre-commit` や `commit-msg` などほかのフックは実行しません。

編集したら `fury browser` を再起動してください。

## コントリビュート

[CONTRIBUTING.md](CONTRIBUTING.md) を参照してください。脆弱性の報告は [SECURITY.md](SECURITY.md) を参照してください。

## ライセンス

fury は [MIT License](LICENSE) で公開しています。
