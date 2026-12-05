// Package scop provides resource scopes and small database/sql adapters.
//
// Use a named error result and defer the owning scope directly:
//
//	func run(conn Conn) (err error) {
//		scope := ConnScope(conn)
//		defer scope.End(&err)
//		return nil
//	}
//
// TxScope commits on success and rolls back on errors or panics. SqlRepo shares
// connections and transactions through returned contexts; nested borrowed scopes
// do not release their parent's resources. CombinedScope has different panic
// semantics, documented on its constructor.
package scop
