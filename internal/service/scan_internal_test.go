package service

import (
	"context"
	"database/sql"
	"testing"

	"github.com/ktsu2i/fury/internal/dbtest"
)

func TestScanAllScanError(t *testing.T) {
	db, _ := dbtest.Open(t)
	rows, err := db.QueryContext(context.Background(), `SELECT 'not a number'`)
	if _, err := scanAll(rows, err, func(rows *sql.Rows, n *int64) error { return rows.Scan(n) }); err == nil {
		t.Error("a failing scan should fail")
	}
}
