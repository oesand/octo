package scop

import (
	"context"
	"database/sql"
	"fmt"
)

// ScanVisit scans rows using a visitor function without unmarshaling into a type.
// Destinations (dest) are passed directly to rows.Scan for each row, allowing raw
// value scanning. The visitor receives the 0-based row index. Returning false stops iteration.
// It always closes rows, including on scan errors and visitor panics.
// A scan error is wrapped with the row index and takes precedence over a close
// error. After a panic, rows are closed and the original panic continues.
// Iteration errors are returned and take precedence over close errors.
func ScanVisit(rows Rows, visitor func(int) bool, dest ...any) (err error) {
	defer func() {
		closeErr := rows.Close()
		if err == nil {
			err = closeErr
		}
	}()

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

	return rows.Err()
}

// ScanFirst scans the first row and always closes rows.
// It returns sql.ErrNoRows for an empty result without an iteration error.
// Scan and iteration errors and sql.ErrNoRows take precedence over close errors;
// otherwise the close error is returned.
func ScanFirst(rows Rows, dest ...any) (err error) {
	defer func() {
		closeErr := rows.Close()
		if err == nil {
			err = closeErr
		}
	}()

	if !rows.Next() {
		if err = rows.Err(); err != nil {
			return err
		}
		return sql.ErrNoRows
	}

	return rows.Scan(dest...)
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
