package scop

import "context"

// Rows is a minimal result set abstraction used by the scan helpers.
// It mirrors the small subset of database/sql rows operations needed for mapping.
type Rows interface {
	Columns() []string
	Next() bool
	// Err reports an iteration error after Next returns false.
	Err() error
	Scan(dest ...any) error
	Close() error
}

// Stmt is a prepared statement. Exec returns the number of affected rows.
// The caller must close the statement and any rows returned by Query.
// Statements returned by the database/sql adapters ignore RowsAffected errors;
// a nil Exec error does not guarantee the affected-row count is available.
type Stmt interface {
	Exec(ctx context.Context, args ...any) (int64, error)
	Query(ctx context.Context, args ...any) (Rows, error)
	Close() error
}

// Exec prepares statements and executes queries with a context.
// Exec returns the number of affected rows. The caller owns returned statements
// and rows and must close them.
// The database/sql adapters ignore RowsAffected errors and return the count
// supplied by the driver. A nil Exec error does not guarantee that count is
// available; check driver support before relying on it for application logic.
type Exec interface {
	Prepare(ctx context.Context, query string) (Stmt, error)
	Exec(ctx context.Context, query string, args ...any) (int64, error)
	Query(ctx context.Context, query string, args ...any) (Rows, error)
}
