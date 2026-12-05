package scop

import "errors"

// Rollback is a sentinel callers may return to request rollback through End.
// End preserves this error; it does not suppress it.
var Rollback = errors.New("rollback")

// Tx is a transaction that can be committed or rolled back.
type Tx interface {
	Rollback() error
	Commit() error
}

// TxScope owns tx and ends it at most once. It panics for a nil interface.
// End rolls back if the supplied error is non-nil, otherwise commits and writes
// the commit error back. Rollback errors are ignored. When deferred directly,
// End rolls back and re-panics after a panic.
func TxScope(tx Tx) Scope {
	if tx == nil {
		panic("scop: tx cannot be nil")
	}
	return &txScope{tx: tx}
}

var _ Scope = &txScope{}

type txScope struct {
	tx Tx
}

func (scope *txScope) End(err *error) {
	if scope.tx == nil {
		return
	}

	if r := recover(); r != nil {
		_ = scope.tx.Rollback()
		scope.tx = nil
		panic(r)
	}

	if err != nil && *err != nil {
		_ = scope.tx.Rollback()
	} else {
		ierr := scope.tx.Commit()
		if err != nil {
			*err = ierr
		}
	}

	scope.tx = nil
}
