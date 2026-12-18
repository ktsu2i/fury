<h1 align="center">
  <img src="assets/logo.png" alt="fury logo" width="128">
  <br>fury
</h1>

<p align="center">
  <strong>Git と Markdown で管理するタスクと独立した PR 一覧</strong>
  <br>
  <br>
  <a href="#主な機能">主な機能</a>
  ·
  <a href="#インストール">インストール</a>
  ·
  <a href="#使い方">使い方</a>
  ·
  <a href="#web-ui">Web UI</a>
  ·
  <a href="https://github.com/ktsu2i/fury/releases/latest">ダウンロード</a>
</p>

<p align="center">
  <a href="https://github.com/ktsu2i/fury/releases/latest"><img src="https://img.shields.io/github/v/release/ktsu2i/fury?style=for-the-badge&label=Release" alt="Latest release"></a>
  <a href="https://github.com/ktsu2i/fury/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/ktsu2i/fury/ci.yml?branch=main&style=for-the-badge&label=CI" alt="CI status"></a>
  <img src="https://img.shields.io/github/go-mod/go-version/ktsu2i/fury?style=for-the-badge&logo=go&label=Go" alt="Go version">
</p>

<p align="center"><a href="README.md">English</a> | <strong>日本語</strong></p>

## 主な機能

fury はローカルの Git リポジトリにタスクを 1 件ずつ Markdown で保存します。CLI、Web UI、普段のエディタで同じファイルを扱えます。作成、検索、状態変更にはネットワーク接続も GitHub アカウントも不要です。

**v0.2.0 の変更点**　SQLite は使わなくなりました。既存の `~/.fury/fury.db` は読み込みも変更もしません。自動移行はありません。タスクの状態は利用者が変更します。PR の作成やマージで状態が変わることはありません。

## インストール

```sh
brew install ktsu2i/tap/fury
```

各 OS 向けのバイナリは [Releases](https://github.com/ktsu2i/fury/releases) にもあります。

`go install github.com/ktsu2i/fury/cmd/fury@latest` でも入りますが、このビルドには Web UI が含まれません（`fury browser` は API だけを提供し、その旨を表示します）。

プルリクエストの表示には GitHub の認証が必要です。fury はトークンを `gh auth token` から取るので、先に `gh auth login` を実行してください。

## 使い方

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

既存の Git リポジトリで `fury init` を実行します。共有設定の `fury.yaml` と保存先を用意し、リポジトリのパスを `~/.config/fury/config.yaml` の `dir` に記録します。`FURY_DIR` はこの設定より優先されます。コードのリポジトリに移動するとリモート URL から対象を判定します。`--repo owner/name` で明示でき、一覧には `--all-repos` も使えます。

### タスクと検索

- 作成時は inbox または todo を選べます。`--file task.md` は YAML の title または冒頭の見出しを読みます。`--stdin` は Markdown や JSON、`--body-file -` は本文やノートの標準入力に対応します。
- `task edit --status` で inbox、todo、in-progress、in-review、done、dismissed を指定します。レビューは任意です。`fury task edit TASK-1 TASK-2 --status todo` のような一括操作は状態変更だけに使えます。
- `task list -q` と保存済みビューの検索構文は共通です。空白区切りは AND、引用符はフレーズ、先頭の `-` は除外です。例は `updated:<3d -type:bug`。既定の検索範囲に完了・却下を含めるには `is:open,closed` を加えます。`--any` は肯定の自由語だけを OR にします。`--file src/auth.ts` で本文とノートを絞れます。

## Web UI

`fury browser` は `127.0.0.1:4747` で Web UI を起動して開きます（ポートは `--port` で変更できます）。コードのリポジトリ内で実行するとそのリポジトリを、それ以外の場所では `repos` の全リポジトリを表示します。同じポートで fury が起動済みなら、ページを開くだけです。CLI やエディタでの編集は自動で反映されます。

- **Inbox** は新しいタスクを日付ごとに表示します。Space で選択してまとめてトリアージでき、U で直前の一括操作を戻せます。Undo は作業ツリーと操作者ごとに記録され、変更対象の状態・優先度・ラベルが一致する場合だけ実行できます。
- **Tasks** は Inbox 以外のタスクを状態ごとに表示します。各グループは折りたためます。Done と Dismissed は最初から畳まれています。
- サイドバーの **Views** は `fury.yaml` の保存済みビューです。開くと絞り込みのドロップダウンに条件が入ります。
- **Pull Requests** は open なプルリクエストを表示します（[プルリクエスト](#プルリクエスト)を参照）。

一覧の上のドロップダウンで、リポジトリ、状態、優先度、ラベルのグループごとに絞り込めます。サイドバーの検索欄はタイトル、本文、ノートを自由語で探します。検索構文を書いても絞り込みにはならず、文字列として探します。

| キー | 操作 |
| --- | --- |
| `/` | 検索欄に移動 |
| `J` / `K` または `↓` / `↑` | 移動 |
| `Space` | 選択（Inbox） |
| `Esc` | 選択を解除 |
| `1`〜`6` | inbox、todo、in-progress、in-review、done、dismissed に変更 |
| `A` / `X` | todo に受理 / 却下 |
| `U` | 直前のトリアージを戻す |

## 設定

### Git と共有設定

`fury.yaml` の `repos`、`labels`、`priorities`、`views` を編集し、設定変更後はブラウザサーバーを再起動してください。`fury label list` と `fury agent-guide` で設定を確認できます。

`git.auto_commit` の既定値は false です。true にすると操作ごとに対象ファイルだけをローカルコミットします。署名やコミットフックを使う場合は false にして Git でコミットしてください。リモートへの同期は手動です。

進行中は `tasks/`、完了は `done/`、却下は `dismissed/` に保存します。3 ディレクトリ全体の最大番号に 1 を加えて採番します。別の clone や worktree で同じ番号が発行された場合は両方の内容を保持し、片方のファイル名と YAML の id を空き番号に変更し、`fury doctor` で確認してください。

## プルリクエスト

Web UI の Pull Requests ページに、`repos` に登録した GitHub リポジトリの open なプルリクエスト（draft とマージキュー中のものを含む）を、次に必要な対応ごとに分けて表示します。`fury browser` はページを開いたときと、開いている間は数分おきに GitHub から取得します。取得結果は 1 分間使い回し、**Refresh from GitHub** で取り直します。ディスクには保存しません。CLI にプルリクエストのコマンドはありません。`gh pr list` や `gh pr status` を使ってください。

## 開発

Go、Node.js、pnpm とリンターは [mise](https://mise.jdx.dev) で、git hooks は [hk](https://hk.jdx.dev) で管理しています。コーディングエージェントは構成とルールを [AGENTS.md](AGENTS.md) で確認してください。Go とフロントエンドのカバレッジはどちらも 100% を保つ必要があります。

```sh
mise install
gh extension install github/gh-actions-lock
hk install
mise run build      # web/ と bin/fury をビルドする
mise run test
mise run coverage   # Go のテストと octocov のカバレッジレポート
mise run lint
(cd web && pnpm coverage && pnpm typecheck)
(cd web && pnpm lint && pnpm fmt:check && pnpm knip)   # oxlint、oxfmt と knip
```

GitHub Actions はコミット SHA で固定し（`uses: actions/checkout@<sha> # v7.0.1`）、`.github/workflows/actions.lock` でロックしています。`uses:` の行を変えたら `gh actions-lock --no-narrow` を実行し、ロックファイルをコミットしてください。CI は arbitre、ghalint、zizmor でワークフローを検査し、ロックファイルを検証します。`mise.toml` のツールのバージョンを変えたら `mise lock` を実行してください。

Web UI を開発するときは、`fury browser --no-open` を起動したまま `cd web && pnpm dev` を実行します。Vite の開発サーバーが API へのリクエストをポート 4747 に転送します。fury を起動せずに作業する場合は、代わりに `pnpm dev:mock` を実行します。開発サーバーがメモリ上のサンプルのタスクと PR で API に応答します。編集した内容は、開発サーバーを再起動すると元に戻ります。

リリースには [tagpr](https://github.com/Songmu/tagpr) を使います。main に push するたびにリリース用のプルリクエストが更新されます。それをマージするとバージョンのタグが付き、GoReleaser が tagpr の作ったドラフトの GitHub Release にバイナリを上げて公開します。パッチより大きく上げるときは、プルリクエストに `tagpr:minor` か `tagpr:major` のラベルを付けてください。Homebrew の formula は [`ktsu2i/homebrew-tap`](https://github.com/ktsu2i/homebrew-tap) にあり、新しい GitHub Release を自動で取り込むので、fury 側にトークンは要りません。
