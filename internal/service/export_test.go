package service

import "database/sql"

// ScanAll exposes scanAll to the external tests.
func ScanAll[T any](rows *sql.Rows, err error, scan func(*sql.Rows, *T) error) ([]T, error) {
	return scanAll(rows, err, scan)
}
