package scop

import (
	"context"
	"database/sql"
)

// WrapSqlConn adapts dbConn to Exec without taking ownership. Exec returns -1
// on execution errors and ignores RowsAffected errors, returning the count
// supplied by the driver. A nil error does not guarantee the count is available;
// check driver support before relying on it. This also applies to prepared
// statements. Columns errors are not exposed by the Rows interface.
func WrapSqlConn(dbConn *sql.Conn) Exec {
	return &sqlConn{dbConn}
}

type sqlConn struct {
	*sql.Conn
}

func (s *sqlConn) Prepare(ctx context.Context, query string) (Stmt, error) {
	stmt, err := s.Conn.PrepareContext(ctx, query)
	if err != nil {
		return nil, err
	}
	return &sqlStmt{stmt}, nil
}

func (s *sqlConn) Exec(ctx context.Context, query string, args ...any) (int64, error) {
	result, err := s.Conn.ExecContext(ctx, query, args...)
	if err != nil {
		return -1, err
	}

	rows, _ := result.RowsAffected()
	return rows, nil
}

func (s *sqlConn) Query(ctx context.Context, query string, args ...any) (Rows, error) {
	rows, err := s.Conn.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	return &sqlRows{rows}, nil
}

// WrapSqlTx adapts dbTx to Exec without committing or rolling it back.
// It has the same result and error conventions as WrapSqlConn.
func WrapSqlTx(dbTx *sql.Tx) Exec {
	return &sqlTx{dbTx}
}

type sqlTx struct {
	*sql.Tx
}

func (s *sqlTx) Prepare(ctx context.Context, query string) (Stmt, error) {
	stmt, err := s.Tx.PrepareContext(ctx, query)
	if err != nil {
		return nil, err
	}
	return &sqlStmt{stmt}, nil
}

func (s *sqlTx) Exec(ctx context.Context, query string, args ...any) (int64, error) {
	result, err := s.Tx.ExecContext(ctx, query, args...)
	if err != nil {
		return -1, err
	}

	rows, _ := result.RowsAffected()
	return rows, nil
}

func (s *sqlTx) Query(ctx context.Context, query string, args ...any) (Rows, error) {
	rows, err := s.Tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	return &sqlRows{rows}, nil
}

type sqlRows struct {
	*sql.Rows
}

func (s *sqlRows) Columns() []string {
	columns, _ := s.Rows.Columns()
	return columns
}

func (s *sqlRows) Next() bool {
	return s.Rows.Next()
}

func (s *sqlRows) Scan(dest ...any) error {
	return s.Rows.Scan(dest...)
}

func (s *sqlRows) Close() error {
	return s.Rows.Close()
}

type sqlStmt struct {
	*sql.Stmt
}

func (s *sqlStmt) Exec(ctx context.Context, args ...any) (int64, error) {
	result, err := s.Stmt.ExecContext(ctx, args...)
	if err != nil {
		return -1, err
	}

	rows, _ := result.RowsAffected()
	return rows, nil
}

func (s *sqlStmt) Query(ctx context.Context, args ...any) (Rows, error) {
	rows, err := s.Stmt.QueryContext(ctx, args...)
	if err != nil {
		return nil, err
	}

	return &sqlRows{rows}, nil
}
