package config

// InitTemplate is the fury.yaml written by fury init.
const InitTemplate = `# fury の設定ファイル
# labels: タスクに付けるlabel。group:value の形で使う（例: type:bug）
labels:
  type:
    description: タスクの種類
    single: true
    values:
      - name: bug
        description: 不具合の修正
      - name: feature
        description: 新しい機能
      - name: refactor
        description: 振る舞いを変えない整理
      - name: test
        description: テストの追加・改善
      - name: docs
        description: ドキュメント
      - name: deps
        description: 依存関係の更新

# priorities: 書いた順が優先順位。claim は上から順に取り出す
priorities:
  values: [high, medium, low]
  default: medium

# views: Web UI のサイドバーに出す保存ビュー
views:
  - name: 未読のInbox
    query: status:inbox is:unseen

# pr_sync: fury browser 起動中にGitHubとPRを同期する間隔（2m〜5m）
pr_sync:
  interval: 3m

# template: fury task create で本文を省略したときの雛形
# template: |
#   ## Problem
#
#   ## 受け入れ条件
`
