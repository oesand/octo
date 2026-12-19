package scop

// Conn is a connection whose lifetime can be managed by a Scope.
type Conn interface {
	Close() error
}

// ConnScope owns conn and closes it once when End is called. It panics for a nil
// interface. End preserves an existing error, otherwise reports the close error.
// When deferred directly, End closes conn and re-panics after a panic.
func ConnScope(conn Conn) Scope {
	if conn == nil {
		panic("scop: conn cannot be nil")
	}
	return &connScope{conn: conn}
}

var _ Scope = &connScope{}

type connScope struct {
	conn Conn
}

func (scope *connScope) End(err *error) {
	if scope.conn == nil {
		return
	}

	if r := recover(); r != nil {
		_ = scope.conn.Close()
		scope.conn = nil
		panic(r)
	}

	ierr := scope.conn.Close()
	if err != nil && *err == nil {
		*err = ierr
	}

	scope.conn = nil
}
