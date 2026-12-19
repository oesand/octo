package scop

import (
	"context"
	"database/sql"

	"github.com/oesand/octo/internal"
)

// NewSqlRepo returns a repository using db. The caller retains ownership of db.
func NewSqlRepo(db *sql.DB) *SqlRepo {
	return &SqlRepo{db}
}

// SqlRepo acquires SQL connections and transactions and carries them in contexts.
// Pass the returned context to nested calls to reuse resources. End each returned
// scope; only the scope that acquired a resource releases it. Do not reuse a
// derived context after its owning scope ends.
//
// Context keys are shared by all SqlRepo instances and are not tied to db.
// Only pass a resource-bearing context to repositories that use the same DB.
// A repository using a different DB would reuse the context connection or
// transaction and execute queries against the original DB instead of its own.
type SqlRepo struct {
	db *sql.DB
}

var (
	connCtxKey = internal.CtxKey{Key: "scop/conn"}
	txCtxKey   = internal.CtxKey{Key: "scop/tx"}
)

// GetExec borrows the context transaction if present, otherwise calls GetConn.
func (r *SqlRepo) GetExec(ctx context.Context) (context.Context, *ScopedExec, error) {
	if tx, ok := ctx.Value(txCtxKey).(*sql.Tx); ok {
		exec := ScopedExec{
			Exec:  WrapSqlTx(tx),
			Scope: NoneScope(),
		}

		return ctx, &exec, nil
	}

	return r.GetConn(ctx)
}

// GetConn borrows the context connection or acquires an owned connection from db.
// It returns a context containing the connection for nested calls.
func (r *SqlRepo) GetConn(ctx context.Context) (context.Context, *ScopedExec, error) {
	if conn, ok := ctx.Value(connCtxKey).(*sql.Conn); ok {
		exec := ScopedExec{
			Exec:  WrapSqlConn(conn),
			Scope: NoneScope(),
		}

		return ctx, &exec, nil
	}

	conn, err := r.db.Conn(ctx)
	if err != nil {
		return ctx, nil, err
	}

	exec := ScopedExec{
		Exec:  WrapSqlConn(conn),
		Scope: ConnScope(conn),
	}

	ctx = context.WithValue(ctx, connCtxKey, conn)

	return ctx, &exec, nil
}

// GetTx borrows the context transaction, ignoring level when reusing one.
// Otherwise it calls GetNewTx with level.
func (r *SqlRepo) GetTx(ctx context.Context, level sql.IsolationLevel) (context.Context, *ScopedExec, error) {
	if tx, ok := ctx.Value(txCtxKey).(*sql.Tx); ok {
		exec := ScopedExec{
			Exec:  WrapSqlTx(tx),
			Scope: NoneScope(),
		}

		return ctx, &exec, nil
	}

	return r.GetNewTx(ctx, level)
}

// GetNewTx always begins a transaction with level, even if ctx contains one.
// It borrows a context connection or acquires a new owned connection. The returned
// scope owns the transaction and any newly acquired connection. A failed begin
// releases a newly acquired connection; on a borrowed connection it returns a nil
// context. The transaction is stored in the returned context.
func (r *SqlRepo) GetNewTx(ctx context.Context, level sql.IsolationLevel) (context.Context, *ScopedExec, error) {
	if conn, ok := ctx.Value(connCtxKey).(*sql.Conn); ok {
		tx, err := conn.BeginTx(ctx, &sql.TxOptions{Isolation: level})
		if err != nil {
			return nil, nil, err
		}

		exec := ScopedExec{
			Exec:  WrapSqlTx(tx),
			Scope: TxScope(tx),
		}

		ctx = context.WithValue(ctx, txCtxKey, tx)

		return ctx, &exec, nil
	}

	conn, err := r.db.Conn(ctx)
	if err != nil {
		return ctx, nil, err
	}

	tx, err := conn.BeginTx(ctx, &sql.TxOptions{Isolation: level})
	if err != nil {
		_ = conn.Close()
		return ctx, nil, err
	}

	ctx = context.WithValue(ctx, connCtxKey, conn)
	ctx = context.WithValue(ctx, txCtxKey, tx)

	exec := ScopedExec{
		Exec:  WrapSqlTx(tx),
		Scope: CombinedScope(conn, tx),
	}

	return ctx, &exec, nil
}
