package scop

import (
	"context"
	"database/sql"
	"fmt"
)

// ScanVisit scans rows using a visitor function without unmarshaling into a type.
// Destinations (dest) are passed directly to rows.Scan for each row, allowing raw
// value scanning. The visitor receives the 0-based row index. Returning false stops iteration.
// It closes rows after iteration (even when stopped early) and returns the close
// error. A scan error is wrapped with the row index and leaves rows open.
// Rows does not expose iteration errors, so these cannot be reported.
func ScanVisit(rows Rows, visitor func(int) bool, dest ...any) error {
	var i int
	for rows.Next() {
		err := rows.Scan(dest...)
		if err != nil {
			return fmt.Errorf("scop: scan [%d]: %w", i, err)
		}

		if !visitor(i) {
			break
		}

		i++
	}

	return rows.Close()
}

// ScanFirst scans the first row and closes rows after a successful scan.
// It returns sql.ErrNoRows for an empty result. Empty results and scan errors
// leave rows open; the caller remains responsible for closing them.
func ScanFirst(rows Rows, dest ...any) error {
	if !rows.Next() {
		return sql.ErrNoRows
	}

	err := rows.Scan(dest...)
	if err != nil {
		return err
	}

	return rows.Close()
}

// QueryVisit runs query with ctx and args, then passes the result to ScanVisit.
// Query errors are returned unchanged; ScanVisit defines result cleanup.
func QueryVisit(exec Exec, ctx context.Context, dest []any, visitor func(int) bool, query string, args ...any) error {
	rows, err := exec.Query(ctx, query, args...)
	if err != nil {
		return err
	}
	return ScanVisit(rows, visitor, dest...)
}

// QueryFirst runs query with ctx and args, then passes the result to ScanFirst.
// Query errors are returned unchanged; ScanFirst defines result cleanup.
func QueryFirst(exec Exec, ctx context.Context, dest []any, query string, args ...any) error {
	rows, err := exec.Query(ctx, query, args...)
	if err != nil {
		return err
	}
	return ScanFirst(rows, dest...)
}
