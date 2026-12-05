package scop

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"testing"
)

type testRows struct {
	values                     []int
	index, scans, closes       int
	scanErr, closeErr, nextErr error
	exhausted                  bool
}

func (r *testRows) Columns() []string { return []string{"value"} }
func (r *testRows) Next() bool {
	if r.index >= len(r.values) {
		r.exhausted = true
		return false
	}
	r.index++
	return true
}
func (r *testRows) Scan(dest ...any) error {
	r.scans++
	if r.scanErr != nil {
		return r.scanErr
	}
	*dest[0].(*int) = r.values[r.index-1]
	return nil
}
func (r *testRows) Close() error { r.closes++; return r.closeErr }
func (r *testRows) Err() error {
	if r.exhausted {
		return r.nextErr
	}
	return nil
}

type executor interface{ Exec }

type queryExec struct {
	executor
	rows  Rows
	err   error
	ctx   context.Context
	query string
	args  []any
}

func (e *queryExec) Query(ctx context.Context, q string, args ...any) (Rows, error) {
	e.ctx = ctx
	e.query = q
	e.args = args
	return e.rows, e.err
}

func TestScanVisit(t *testing.T) {
	failure := errors.New("failed")
	for _, tc := range []struct {
		name              string
		values            []int
		stop              bool
		scanErr, closeErr error
		want              []int
		wantErr           error
		closes            int
	}{
		{name: "all", values: []int{4, 5}, want: []int{4, 5}, closes: 1},
		{name: "empty", closes: 1},
		{name: "stop", values: []int{4, 5}, stop: true, want: []int{4}, closes: 1},
		{name: "scan error", values: []int{4}, scanErr: failure, wantErr: failure, closes: 1},
		{name: "close error", closeErr: failure, wantErr: failure, closes: 1},
		{name: "scan error wins", values: []int{4}, scanErr: failure, closeErr: errors.New("close"), wantErr: failure, closes: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &testRows{values: tc.values, scanErr: tc.scanErr, closeErr: tc.closeErr}
			var value int
			var got []int
			err := ScanVisit(r, func(i int) bool {
				if i != len(got) {
					t.Fatalf("index %d", i)
				}
				got = append(got, value)
				return !tc.stop
			}, &value)
			if !errors.Is(err, tc.wantErr) || !reflect.DeepEqual(got, tc.want) || r.closes != tc.closes {
				t.Fatalf("err=%v values=%v closes=%d", err, got, r.closes)
			}
			if tc.scanErr != nil && !strings.Contains(err.Error(), "scan [0]") {
				t.Fatal(err)
			}
		})
	}
}
func TestScanFirst(t *testing.T) {
	failure := errors.New("failed")
	for _, tc := range []struct {
		name                       string
		values                     []int
		scanErr, closeErr, wantErr error
		closes                     int
	}{
		{name: "first", values: []int{8, 9}, closes: 1},
		{name: "empty", wantErr: sql.ErrNoRows, closes: 1},
		{name: "scan error", values: []int{8}, scanErr: failure, wantErr: failure, closes: 1},
		{name: "close error", values: []int{8}, closeErr: failure, wantErr: failure, closes: 1},
		{name: "scan error wins", values: []int{8}, scanErr: failure, closeErr: errors.New("close"), wantErr: failure, closes: 1},
		{name: "empty error wins", closeErr: failure, wantErr: sql.ErrNoRows, closes: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &testRows{values: tc.values, scanErr: tc.scanErr, closeErr: tc.closeErr}
			var value int
			err := ScanFirst(r, &value)
			if err != tc.wantErr || r.closes != tc.closes {
				t.Fatalf("err=%v closes=%d", err, r.closes)
			}
			if tc.scanErr == nil && len(tc.values) > 0 && (value != 8 || r.scans != 1) {
				t.Fatalf("value=%d scans=%d", value, r.scans)
			}
		})
	}
}
func TestQueryHelpers(t *testing.T) {
	for _, first := range []bool{false, true} {
		for _, fail := range []bool{false, true} {
			r := &testRows{values: []int{7}}
			e := &queryExec{rows: r}
			failure := errors.New("query")
			if fail {
				e.err = failure
			}
			ctx, cancel := context.WithCancel(context.Background())
			var value int
			var err error
			if first {
				err = QueryFirst(e, ctx, []any{&value}, "select ?", 3)
			} else {
				err = QueryVisit(e, ctx, []any{&value}, func(int) bool { return true }, "select ?", 3)
			}
			cancel()
			if e.ctx != ctx || e.query != "select ?" || !reflect.DeepEqual(e.args, []any{3}) {
				t.Fatal("query arguments were not forwarded")
			}
			if fail {
				if err != failure || r.index != 0 {
					t.Fatalf("err=%v index=%d", err, r.index)
				}
			} else if err != nil || value != 7 || r.closes != 1 {
				t.Fatalf("err=%v value=%d closes=%d", err, value, r.closes)
			}
		}
	}
}

func TestScanVisitClosesOnVisitorPanic(t *testing.T) {
	rows := &testRows{values: []int{1}, closeErr: errors.New("close")}
	marker := errors.New("visitor panic")
	var value int
	func() {
		defer func() {
			if got := recover(); got != marker {
				t.Fatalf("panic=%v; want original panic", got)
			}
		}()
		_ = ScanVisit(rows, func(int) bool { panic(marker) }, &value)
	}()
	if rows.closes != 1 {
		t.Fatalf("closes=%d; want 1", rows.closes)
	}
}

func TestQueryHelpersCloseOnScanError(t *testing.T) {
	for _, first := range []bool{false, true} {
		failure := errors.New("scan")
		rows := &testRows{values: []int{1}, scanErr: failure}
		exec := &queryExec{rows: rows}
		var value int
		var err error
		if first {
			err = QueryFirst(exec, context.Background(), []any{&value}, "select")
		} else {
			err = QueryVisit(exec, context.Background(), []any{&value}, func(int) bool { t.Fatal("visitor called after scan error"); return true }, "select")
		}
		if !errors.Is(err, failure) || rows.closes != 1 {
			t.Fatalf("first=%v err=%v closes=%d", first, err, rows.closes)
		}
	}
}

func TestScanIterationErrors(t *testing.T) {
	failure := errors.New("read failed")
	for _, tc := range []struct {
		name   string
		first  bool
		values []int
	}{
		{name: "visit before first"},
		{name: "visit after rows", values: []int{4, 5}},
		{name: "first before first", first: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := &testRows{values: tc.values, nextErr: failure, closeErr: errors.New("close failed")}
			var value, visits int
			var err error
			if tc.first {
				err = ScanFirst(rows, &value)
			} else {
				err = ScanVisit(rows, func(int) bool { visits++; return true }, &value)
			}
			if err != failure {
				t.Fatalf("err=%v; want read failure", err)
			}
			if rows.closes != 1 {
				t.Fatalf("closes=%d", rows.closes)
			}
			if visits != len(tc.values) {
				t.Fatalf("visits=%d", visits)
			}
		})
	}
}

func TestScanEarlyStopDoesNotReadRemainingRows(t *testing.T) {
	for _, first := range []bool{false, true} {
		rows := &testRows{values: []int{4, 5}, nextErr: errors.New("later read failure")}
		var value int
		var err error
		if first {
			err = ScanFirst(rows, &value)
		} else {
			err = ScanVisit(rows, func(int) bool { return false }, &value)
		}
		if err != nil || value != 4 || rows.index != 1 || rows.exhausted || rows.closes != 1 {
			t.Fatalf("first=%v err=%v rows=%+v", first, err, rows)
		}
	}
}
