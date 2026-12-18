# fury

AI Agent向けのタスク・PR管理ツールです。Agentが見つけたタスクを人間がトリアージし、Agentが実装してPRを出すまでを1つのSQLiteで管理します。

入口は2つあり、どちらも同じバイナリと同じデータベース（`~/.fury/fury.db`）を使います。

- **CLI**: Agentと人間が使います。起票、検索、claim、PRの同期をすべてCLIで行えます
- **Web UI**（`fury browser`）: 人間が俯瞰して判断する場所です。InboxでAIが見つけたタスクをキーボードでさばき、Pull Requestsで成果物を管理します

## インストール

```sh
brew install --cask ktsu2i/tap/fury
```

[Releases](https://github.com/ktsu2i/fury/releases) から各OS向けのバイナリも取れます。

`go install github.com/ktsu2i/fury/cmd/fury@latest` でも入りますが、この方法ではWeb UIが含まれません（`fury browser` はAPIだけを起動し、その旨を表示します）。

PRの同期にはGitHubの認証が要ります。fury は `gh auth token` からトークンを取るので、先に `gh auth login` を済ませてください。

## 使い方

```sh
cd your-repo
fury init                       # fury.yaml を作り、リポジトリを登録する
fury browser                    # Web UIを開く（Ctrl+C で終了）
```

### タスク

```sh
fury task create "RSSの日付をJSTに揃える" --label type:bug --priority high
fury task list -q "status:inbox is:unseen"
fury task view TASK-142
fury task approve TASK-142 TASK-143          # inbox → todo
fury task dismiss TASK-150 --note "仕様どおり" # → dismissed
fury task search refresh token --compact     # done と dismissed も含めて全文検索
```

### Agent

```sh
fury agent-guide                              # Agent向けの使い方（Markdown）
fury task claim --next --agent claude --json  # 次のtodoを確保する。なければ終了コード 2
fury task view TASK-142 --for-agent           # クラウドセッションに渡すプロンプト
fury run update TASK-142 --session-url https://… --extend 1h
fury run finish TASK-142
fury pr sync                                  # PRを取り込み、タスクを in-review / done に進める
```

PRは、ブランチ名に `TASK-142` を含めるか、PRの本文かコミットに `Task-ID: TASK-142` の行を書くとタスクに紐付きます。

### クエリ文法

`fury task list -q` とWeb UIのクエリバーで共通です。語はANDで組み合わさり、先頭の `-` で否定します。

| 書き方 | 意味 |
|---|---|
| `repo:blog` `repo:owner/name` | リポジトリ |
| `status:inbox` `status:todo,in-progress` | ステータス |
| `priority:high` | priority |
| `type:bug` `area:auth` | label |
| `created:today` `created:7d` `created:>2026-12-01` `updated:<3d` | 日付 |
| `is:unseen` `is:updated` `is:open` `is:closed` `is:stalled` | 状態 |
| `refresh` `"refresh token"` | 全文検索 |

## fury.yaml

```yaml
labels:
  type:
    description: タスクの種類
    single: true          # 1つのタスクに1つだけ
    values:
      - name: bug
        description: 不具合の修正
      - feature
priorities:
  values: [high, medium, low]   # 書いた順が優先順位
  default: medium
views:                          # Web UIのサイドバーに出す保存ビュー
  - name: 未読のInbox
    query: status:inbox is:unseen
pr_sync:
  interval: 3m                  # fury browser 起動中の同期間隔（2m〜5m）
```

## 開発

Go、Node.js、pnpm、リンターは [mise](https://mise.jdx.dev) で、gitフックは [hk](https://hk.jdx.dev) で管理しています。

```sh
mise install
hk install
mise run build      # web/ をビルドして bin/fury を作る
mise run test
mise run lint
mise run generate   # sqlc と TypeScript の型を作り直す
```

Web UIの開発では、`fury browser --no-open` を起動したまま `cd web && pnpm dev` を実行すると、Viteの開発サーバーがAPIへのリクエストを4747番に転送します。

リリースは `v*` タグをpushするとGitHub Actionsで行われます。Homebrewのcaskを更新するには、`ktsu2i/homebrew-tap` リポジトリと、そこに書き込めるトークンを入れたシークレット `HOMEBREW_TAP_GITHUB_TOKEN` が必要です。
