package scop

// Scope manages the lifetime of a resource. Scopes are not safe for concurrent use.
type Scope interface {
	// End releases owned resources. Defer it directly with a pointer to the named
	// return error: defer scope.End(&err). A nil pointer discards cleanup errors.
	End(err *error)
}

// ScopedExec pairs an executor with its resource ownership scope.
// Call End when finished, including when execution fails.
type ScopedExec struct {
	Exec
	Scope
}

// NoneScope returns a scope whose End does nothing, for borrowed resources.
func NoneScope() Scope {
	return &noneScope{}
}

type noneScope struct{}

func (n noneScope) End(*error) {}

// CombinedScope ends tx before closing conn. Either resource may be nil.
// It preserves the operation or commit error ahead of a close error.
// Call End exactly once: each call attempts to end both resources again.
// Unlike TxScope and ConnScope, its End does not intercept panics; defer it
// only when transaction outcome is represented by the supplied error.
func CombinedScope(conn Conn, tx Tx) Scope {
	return &combinedScope{
		connScope: connScope{conn: conn},
		txScope:   txScope{tx: tx},
	}
}

type combinedScope struct {
	connScope
	txScope
}

func (n combinedScope) End(err *error) {
	n.txScope.End(err)
	n.connScope.End(err)
}
