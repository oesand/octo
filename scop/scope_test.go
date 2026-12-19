package scop

import (
	"errors"
	"reflect"
	"testing"
)

type resource struct {
	calls               []string
	closeErr, commitErr error
}

func (r *resource) Close() error  { r.calls = append(r.calls, "close"); return r.closeErr }
func (r *resource) Commit() error { r.calls = append(r.calls, "commit"); return r.commitErr }
func (r *resource) Rollback() error {
	r.calls = append(r.calls, "rollback")
	return errors.New("rollback failed")
}

func TestScopes(t *testing.T) {
	failure := errors.New("operation")
	cleanup := errors.New("cleanup")
	for _, tc := range []struct {
		name                               string
		kind                               string
		initial, closeErr, commitErr, want error
		calls                              []string
	}{
		{name: "close", kind: "conn", calls: []string{"close"}},
		{name: "close error", kind: "conn", closeErr: cleanup, want: cleanup, calls: []string{"close"}},
		{name: "preserve error", kind: "conn", initial: failure, closeErr: cleanup, want: failure, calls: []string{"close"}},
		{name: "commit", kind: "tx", calls: []string{"commit"}},
		{name: "commit error", kind: "tx", commitErr: cleanup, want: cleanup, calls: []string{"commit"}},
		{name: "rollback", kind: "tx", initial: failure, want: failure, calls: []string{"rollback"}},
		{name: "sentinel", kind: "tx", initial: Rollback, want: Rollback, calls: []string{"rollback"}},
		{name: "combined", kind: "both", calls: []string{"commit", "close"}},
		{name: "combined commit error", kind: "both", commitErr: failure, closeErr: cleanup, want: failure, calls: []string{"commit", "close"}},
		{name: "combined rollback", kind: "both", initial: failure, want: failure, calls: []string{"rollback", "close"}},
		{name: "none", kind: "none", initial: failure, want: failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &resource{closeErr: tc.closeErr, commitErr: tc.commitErr}
			var s Scope
			switch tc.kind {
			case "conn":
				s = ConnScope(r)
			case "tx":
				s = TxScope(r)
			case "both":
				s = CombinedScope(r, r)
			default:
				s = NoneScope()
			}
			err := tc.initial
			s.End(&err)
			s.End(&err)
			if err != tc.want || !reflect.DeepEqual(r.calls, tc.calls) {
				t.Fatalf("err=%v calls=%v; want %v %v", err, r.calls, tc.want, tc.calls)
			}
		})
	}
}

func TestScopeNilError(t *testing.T) {
	for _, kind := range []string{"conn", "tx", "both"} {
		t.Run(kind, func(t *testing.T) {
			r := &resource{}
			var s Scope
			switch kind {
			case "conn":
				s = ConnScope(r)
			case "tx":
				s = TxScope(r)
			case "both":
				s = CombinedScope(r, r)
			}
			s.End(nil)
			s.End(nil)
			want := []string{"close"}
			if kind == "tx" {
				want = []string{"commit"}
			}
			if kind == "both" {
				want = []string{"commit", "close"}
			}
			if !reflect.DeepEqual(r.calls, want) {
				t.Fatal(r.calls)
			}
		})
	}
	CombinedScope(nil, nil).End(nil)
}

func TestScopePanic(t *testing.T) {
	for _, kind := range []string{"conn", "tx"} {
		t.Run(kind, func(t *testing.T) {
			r := &resource{}
			var s Scope
			if kind == "conn" {
				s = ConnScope(r)
			} else {
				s = TxScope(r)
			}
			marker := &struct{}{}
			func() {
				defer func() {
					if got := recover(); got != marker {
						t.Fatalf("panic=%v", got)
					}
				}()
				defer s.End(nil)
				panic(marker)
			}()
			s.End(nil)
			want := "close"
			if kind == "tx" {
				want = "rollback"
			}
			if !reflect.DeepEqual(r.calls, []string{want}) {
				t.Fatal(r.calls)
			}
		})
	}
}

func TestNilScopeResourcesPanic(t *testing.T) {
	for _, newScope := range []func() Scope{func() Scope { return ConnScope(nil) }, func() Scope { return TxScope(nil) }} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("expected panic")
				}
			}()
			newScope()
		}()
	}
}

func TestCombinedScopeRepeatedEnd(t *testing.T) {
	r := &resource{}
	s := CombinedScope(r, r)
	s.End(nil)
	s.End(nil)
	if !reflect.DeepEqual(r.calls, []string{"commit", "close"}) {
		t.Fatal(r.calls)
	}
}

func TestCombinedScopePanic(t *testing.T) {
	for _, mode := range []string{"nil pointer", "nil error", "existing error"} {
		t.Run(mode, func(t *testing.T) {
			failure := errors.New("operation")
			var outcome error
			var errPtr *error
			if mode != "nil pointer" {
				errPtr = &outcome
			}
			if mode == "existing error" {
				outcome = failure
			}
			r := &resource{closeErr: errors.New("close failed")}
			s := CombinedScope(r, r)
			marker := errors.New("panic")
			func() {
				defer func() {
					if got := recover(); got != marker {
						t.Fatalf("panic=%v; want original panic", got)
					}
				}()
				defer s.End(errPtr)
				panic(marker)
			}()
			s.End(errPtr)
			if !reflect.DeepEqual(r.calls, []string{"rollback", "close"}) {
				t.Fatalf("calls=%v; want rollback then close exactly once", r.calls)
			}
			if mode == "existing error" {
				if outcome != failure {
					t.Fatalf("error=%v", outcome)
				}
			} else if outcome != nil {
				t.Fatalf("error=%v", outcome)
			}
		})
	}
}
