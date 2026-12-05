package scop

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"reflect"
	"testing"
)

type dbState struct {
	calls     []string
	fail      string
	isolation driver.IsolationLevel
	query     string
	args      []driver.NamedValue
}

var dbFailure = errors.New("driver failure")

type testConnector struct{ s *dbState }

func (c testConnector) Connect(context.Context) (driver.Conn, error) { return &driverConn{c.s}, nil }
func (c testConnector) Driver() driver.Driver                        { return testDriver{c.s} }

type testDriver struct{ s *dbState }

func (d testDriver) Open(string) (driver.Conn, error) { return &driverConn{d.s}, nil }

type driverConn struct{ s *dbState }

func (c *driverConn) Prepare(q string) (driver.Stmt, error) {
	return c.PrepareContext(context.Background(), q)
}
func (c *driverConn) Close() error { return nil }
func (c *driverConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}
func (c *driverConn) BeginTx(_ context.Context, o driver.TxOptions) (driver.Tx, error) {
	c.s.calls = append(c.s.calls, "begin")
	c.s.isolation = o.Isolation
	if c.s.fail == "begin" {
		return nil, dbFailure
	}
	return &driverTx{c.s}, nil
}
func (c *driverConn) PrepareContext(_ context.Context, q string) (driver.Stmt, error) {
	c.s.query = q
	if c.s.fail == "prepare" {
		return nil, dbFailure
	}
	return &driverStmt{c.s}, nil
}
func (c *driverConn) ExecContext(_ context.Context, q string, a []driver.NamedValue) (driver.Result, error) {
	c.s.query = q
	c.s.args = a
	if c.s.fail == "exec" {
		return nil, dbFailure
	}
	return driver.RowsAffected(2), nil
}
func (c *driverConn) QueryContext(_ context.Context, q string, a []driver.NamedValue) (driver.Rows, error) {
	c.s.query = q
	c.s.args = a
	if c.s.fail == "query" {
		return nil, dbFailure
	}
	return &driverRows{}, nil
}

type driverTx struct{ s *dbState }

func (tx *driverTx) Commit() error   { tx.s.calls = append(tx.s.calls, "commit"); return nil }
func (tx *driverTx) Rollback() error { tx.s.calls = append(tx.s.calls, "rollback"); return nil }

type driverStmt struct{ s *dbState }

func (s *driverStmt) Close() error  { s.s.calls = append(s.s.calls, "stmt close"); return nil }
func (s *driverStmt) NumInput() int { return -1 }
func (s *driverStmt) Exec(a []driver.Value) (driver.Result, error) {
	if s.s.fail == "exec" {
		return nil, dbFailure
	}
	return driver.RowsAffected(2), nil
}
func (s *driverStmt) Query(a []driver.Value) (driver.Rows, error) {
	if s.s.fail == "query" {
		return nil, dbFailure
	}
	return &driverRows{}, nil
}

type driverRows struct{ done bool }

func (r *driverRows) Columns() []string { return []string{"value"} }
func (r *driverRows) Close() error      { return nil }
func (r *driverRows) Next(v []driver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done = true
	v[0] = int64(42)
	return nil
}
func openTestDB(t *testing.T) (*sql.DB, *dbState) {
	t.Helper()
	s := &dbState{}
	db := sql.OpenDB(testConnector{s})
	t.Cleanup(func() { db.Close() })
	return db, s
}

func TestSQLAdapters(t *testing.T) {
	for _, transaction := range []bool{false, true} {
		t.Run(map[bool]string{false: "connection", true: "transaction"}[transaction], func(t *testing.T) {
			db, s := openTestDB(t)
			ctx := context.Background()
			conn, err := db.Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			var e Exec = WrapSqlConn(conn)
			if transaction {
				tx, err := conn.BeginTx(ctx, nil)
				if err != nil {
					t.Fatal(err)
				}
				defer tx.Rollback()
				e = WrapSqlTx(tx)
			}
			n, err := e.Exec(ctx, "update ?", 5)
			if err != nil || n != 2 || s.query != "update ?" || len(s.args) != 1 || s.args[0].Value != int64(5) {
				t.Fatalf("exec: n=%d err=%v args=%v", n, err, s.args)
			}
			checkRows := func(rows Rows, err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(rows.Columns(), []string{"value"}) {
					t.Fatal(rows.Columns())
				}
				var value int
				if !rows.Next() {
					t.Fatal("missing row")
				}
				if err := rows.Scan(&value); err != nil || value != 42 {
					t.Fatalf("scan: %d %v", value, err)
				}
				if rows.Next() {
					t.Fatal("extra row")
				}
				if err := rows.Close(); err != nil {
					t.Fatal(err)
				}
			}
			rows, err := e.Query(ctx, "select ?", 6)
			checkRows(rows, err)
			stmt, err := e.Prepare(ctx, "prepared")
			if err != nil {
				t.Fatal(err)
			}
			n, err = stmt.Exec(ctx, 7)
			if n != 2 || err != nil {
				t.Fatalf("stmt exec %d %v", n, err)
			}
			rows, err = stmt.Query(ctx, 8)
			checkRows(rows, err)
			s.fail = "exec"
			if n, err = e.Exec(ctx, "bad"); n != -1 || !errors.Is(err, dbFailure) {
				t.Fatalf("exec failure %d %v", n, err)
			}
			if n, err = stmt.Exec(ctx); n != -1 || !errors.Is(err, dbFailure) {
				t.Fatalf("stmt exec failure %d %v", n, err)
			}
			s.fail = "query"
			if rows, err = e.Query(ctx, "bad"); rows != nil || !errors.Is(err, dbFailure) {
				t.Fatalf("query failure %v %v", rows, err)
			}
			if rows, err = stmt.Query(ctx); rows != nil || !errors.Is(err, dbFailure) {
				t.Fatalf("stmt query failure %v %v", rows, err)
			}
			s.fail = "prepare"
			if stmt, err := e.Prepare(ctx, "bad"); stmt != nil || !errors.Is(err, dbFailure) {
				t.Fatalf("prepare failure %v %v", stmt, err)
			}
			if err := stmt.Close(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSqlRepoConnections(t *testing.T) {
	db, _ := openTestDB(t)
	r := NewSqlRepo(db)
	ctx := context.Background()
	ownedCtx, owned, err := r.GetExec(ctx)
	if err != nil {
		t.Fatal(err)
	}
	borrowedCtx, borrowed, err := r.GetConn(ownedCtx)
	if err != nil || borrowedCtx != ownedCtx {
		t.Fatalf("borrow: %v", err)
	}
	borrowed.End(nil)
	if db.Stats().InUse != 1 {
		t.Fatal("borrowed scope released connection")
	}
	owned.End(nil)
	if db.Stats().InUse != 0 {
		t.Fatal("owned connection not released")
	}
	db.Close()
	gotCtx, e, err := r.GetConn(ctx)
	if err == nil || e != nil || gotCtx != ctx {
		t.Fatalf("closed db: %v %v", e, err)
	}
}

func TestSqlRepoTransactions(t *testing.T) {
	for _, borrowConn := range []bool{false, true} {
		for _, rollback := range []bool{false, true} {
			t.Run(map[bool]string{false: "owned", true: "borrowed"}[borrowConn]+map[bool]string{false: " commit", true: " rollback"}[rollback], func(t *testing.T) {
				db, s := openTestDB(t)
				r := NewSqlRepo(db)
				ctx := context.Background()
				var parent *ScopedExec
				var err error
				if borrowConn {
					ctx, parent, err = r.GetConn(ctx)
					if err != nil {
						t.Fatal(err)
					}
					defer parent.End(nil)
				}
				txCtx, owner, err := r.GetTx(ctx, sql.LevelSerializable)
				if err != nil {
					t.Fatal(err)
				}
				if s.isolation != driver.IsolationLevel(sql.LevelSerializable) {
					t.Fatal(s.isolation)
				}
				for _, get := range []func(context.Context) (context.Context, *ScopedExec, error){r.GetExec, func(ctx context.Context) (context.Context, *ScopedExec, error) {
					return r.GetTx(ctx, sql.LevelReadCommitted)
				}} {
					gotCtx, borrowed, err := get(txCtx)
					if err != nil || gotCtx != txCtx {
						t.Fatalf("reuse: %v", err)
					}
					borrowed.End(nil)
				}
				if !reflect.DeepEqual(s.calls, []string{"begin"}) {
					t.Fatal(s.calls)
				}
				var outcome error
				if rollback {
					outcome = Rollback
				}
				owner.End(&outcome)
				owner.End(&outcome)
				want := "commit"
				if rollback {
					want = "rollback"
				}
				if !reflect.DeepEqual(s.calls, []string{"begin", want}) {
					t.Fatal(s.calls)
				}
				wantInUse := 0
				if borrowConn {
					wantInUse = 1
				}
				if db.Stats().InUse != wantInUse {
					t.Fatal(db.Stats())
				}
			})
		}
	}
}

func TestSqlRepoBeginFailure(t *testing.T) {
	for _, borrowConn := range []bool{false, true} {
		db, s := openTestDB(t)
		r := NewSqlRepo(db)
		ctx := context.Background()
		var parent *ScopedExec
		if borrowConn {
			var err error
			ctx, parent, err = r.GetConn(ctx)
			if err != nil {
				t.Fatal(err)
			}
		}
		s.fail = "begin"
		gotCtx, e, err := r.GetNewTx(ctx, sql.LevelDefault)
		if !errors.Is(err, dbFailure) || e != nil {
			t.Fatalf("begin failure %v %v", e, err)
		}
		if borrowConn {
			if gotCtx != nil || db.Stats().InUse != 1 {
				t.Fatal("borrowed connection lost")
			}
			parent.End(nil)
		} else if gotCtx != ctx || db.Stats().InUse != 0 {
			t.Fatal("owned connection leaked")
		}
	}
	db, _ := openTestDB(t)
	db.Close()
	ctx := context.Background()
	gotCtx, e, err := NewSqlRepo(db).GetNewTx(ctx, sql.LevelDefault)
	if err == nil || e != nil || gotCtx != ctx {
		t.Fatalf("closed db: %v %v", e, err)
	}
}

func TestSqlRepoGetNewTxDoesNotReuseTransaction(t *testing.T) {
	db, s := openTestDB(t)
	r := NewSqlRepo(db)
	// A transaction-only context must not cause GetNewTx to return the existing tx.
	conn, err := db.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	tx, err := conn.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	ctx := context.WithValue(context.Background(), txCtxKey, tx)
	newCtx, owner, err := r.GetNewTx(ctx, sql.LevelReadCommitted)
	if err != nil {
		t.Fatal(err)
	}
	if newCtx.Value(txCtxKey) == tx {
		t.Fatal("transaction reused")
	}
	owner.End(nil)
	if !reflect.DeepEqual(s.calls, []string{"begin", "begin", "commit"}) {
		t.Fatal(s.calls)
	}
}
