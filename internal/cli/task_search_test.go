package cli

import (
	"strings"
	"testing"
)

func TestTaskSearch(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	e.mustRun("task", "create", "Refresh Tokenの検証を改善する", "-b", "src/auth/refresh.ts で期限切れと不正が同じエラーになる")
	e.mustRun("task", "create", "トークンの有効期限を延ばす", "-b", "refresh の間隔")
	e.mustRun("task", "create", "RSSの日付をJSTに揃える")
	e.mustRun("task", "dismiss", "TASK-3")
	e.mustRun("task", "append", "TASK-2", "ログイン画面でも起きる")

	lines := func(out string) []string { return strings.Split(strings.TrimSpace(out), "\n") }

	// Title match ranks above body match.
	out := e.mustRun("task", "search", "refresh", "--compact")
	if l := lines(out); len(l) != 2 || !strings.HasPrefix(l[0], "TASK-1 ") || !strings.HasPrefix(l[1], "TASK-2 ") {
		t.Errorf("ranking:\n%s", out)
	}
	out = e.mustRun("task", "search", "refresh", "期限切れ", "--compact")
	if l := lines(out); len(l) != 1 || !strings.HasPrefix(l[0], "TASK-1 ") {
		t.Errorf("AND:\n%s", out)
	}
	out = e.mustRun("task", "search", "期限切れ", "JST", "--any", "--compact")
	if l := lines(out); len(l) != 2 {
		t.Errorf("OR:\n%s", out)
	}
	// Dismissed tasks are included.
	out = e.mustRun("task", "search", "日付", "--compact")
	if !strings.Contains(out, "TASK-3 dismissed") {
		t.Errorf("dismissed:\n%s", out)
	}
	out = e.mustRun("task", "search", "--file", "src/auth/refresh.ts", "--compact")
	if l := lines(out); len(l) != 1 || !strings.HasPrefix(l[0], "TASK-1 ") {
		t.Errorf("file:\n%s", out)
	}
	// Notes are indexed.
	out = e.mustRun("task", "search", "ログイン画面", "--compact")
	if !strings.Contains(out, "TASK-2") {
		t.Errorf("notes:\n%s", out)
	}
	// Edits re-index.
	e.mustRun("task", "edit", "TASK-3", "--title", "フィードのタイムゾーン")
	out = e.mustRun("task", "search", "タイムゾーン", "--compact")
	if !strings.Contains(out, "TASK-3") {
		t.Errorf("reindex:\n%s", out)
	}
	if _, err := e.run("task", "search"); err == nil {
		t.Error("empty search should fail")
	}
}
