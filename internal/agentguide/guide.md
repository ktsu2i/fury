# fury: Agent向けの使い方

fury はタスクとPRを管理するCLIです。データは `~/.fury/fury.db` にあり、すべての操作はCLIで行えます。
書き込むときは `FURY_ACTOR` にあなたの役割（`scout`、`dispatch`、`claude` など）を入れてください。notesの作者として残ります。

対象リポジトリ: {{.Repository}}

## 役割

- **Scout**: コードを調べてタスクを見つけ、inboxに起票する。人間が採用（todo）か却下（dismissed）を決める
- **Dispatch**: todoのタスクをclaimで取り出し、クラウドセッションに実装させてPRを出す

## Scoutの手順

1. `fury label list --json` で使えるlabelを確認する。定義にないlabelは付けられない
2. 起票の前に重複を確かめる。言い回しを変えて何度か検索し、関係するファイルのパスでも探す。doneとdismissedも結果に出る
   ```sh
   fury task search refresh token --compact
   fury task search トークン 期限切れ --any --compact
   fury task search --file src/auth/refresh.ts --compact
   ```
3. 重複が見つかったら、新しく起票せずに追記する
   ```sh
   FURY_ACTOR=scout fury task append TASK-142 "src/auth/session.ts でも同じ問題がある"
   ```
   却下済み（dismissed）のタスクと同じ内容なら、起票しない。notesの却下理由を読むこと
4. 新しいタスクはinboxに起票する。複数あるときは配列でまとめて渡せる
   ```sh
   echo '[{"title":"...","body":"...","labels":["type:bug"],"priority":"high"}]' \
     | FURY_ACTOR=scout fury task create --stdin --json
   ```
   本文は自由なMarkdown。問題、根拠（ファイルのパスと行）、直し方の案を書くと人間が判断しやすい

## Dispatchの手順

1. 次のタスクを取り出す。取り出せないときは終了コード 2
   ```sh
   fury task claim --next --agent claude --json
   ```
   返ってくる `run.id` と `run.branch` を控える
2. クラウドセッションに渡すプロンプトを作る
   ```sh
   fury task view TASK-142 --for-agent
   ```
3. セッションを始めたらURLを記録する。長い作業ではleaseを延ばす（既定1時間。切れるとStalledになる）
   ```sh
   fury run update TASK-142 --session-url https://... --extend 1h
   ```
4. 終わったら完了にする。続けられないときは手放してtodoに戻す
   ```sh
   fury run finish TASK-142
   fury run release TASK-142 --note "理由"
   ```
5. PRの状態を取り込む（fury browser を起動していないとき）
   ```sh
   fury pr sync
   ```

## PRとタスクの紐付け

次のどちらかでPRがタスクに紐付き、PRが出るとin-review、マージでdoneに自動で進みます。

- ブランチ名を `fury/TASK-142-...`（claimが返すbranch）にする
- PRの本文かコミットメッセージに `Task-ID: TASK-142` の行を書く

## ステータス

`inbox → todo → in-progress → in-review → done`、inboxかtodoから `dismissed`。
人間が動かすのは inbox から todo / dismissed だけで、ほかはclaimとPRの同期で自動で変わります。

## クエリ文法（`fury task list -q`）

語はANDで組み合わさり、先頭の `-` で否定します。

| 書き方 | 意味 |
|---|---|
| `repo:blog` `repo:owner/name` | リポジトリ |
| `status:inbox` `status:todo,in-progress` | ステータス（カンマはOR） |
| `priority:high` | priority |
| `type:bug` `area:auth` | label（それ以外の key:value） |
| `created:today` `created:7d` `created:>2026-12-01` `updated:<3d` | 日付 |
| `is:unseen` `is:updated` `is:open` `is:closed` `is:stalled` | 状態 |
| `id:TASK-142` | ID |
| `sort:priority` | 並び順（created / updated / priority） |
| `refresh` `"refresh token"` | 全文検索 |

`status:` か `is:open` / `is:closed` がなければ、doneとdismissedは出ません。

## 出力形式

一覧と詳細は `--compact`（1件1行）、`--json`、`--md` を選べます。Agentは `--compact` か `--json` を使ってください。
タスクのJSON:

```json
{
  "id": "TASK-142", "number": 142, "repository": "owner/name",
  "title": "...", "body": "Markdown", "status": "todo", "priority": "high",
  "labels": ["type:bug"], "notes": [{"body": "...", "author": "scout", "created_at": "..."}],
  "unseen": true, "updated": false, "created_at": "...", "updated_at": "...",
  "run": {"id": 12, "agent": "claude", "branch": "fury/TASK-142-...", "state": "running", "lease_expires_at": "..."},
  "pull_requests": [{"number": 31, "title": "...", "url": "...", "state": "open", "group": "waiting_for_ci"}],
  "stalled": false
}
```

## このリポジトリのlabel

{{.Labels}}

priority: {{.Priorities}}（既定 {{.DefaultPriority}}。書いた順に高い）
