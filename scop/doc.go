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
// TxScope and CombinedScope commit on success and roll back on errors or panics.
// SqlRepo shares connections and transactions through returned contexts; nested
// borrowed scopes do not release their parent's resources.
// Resource-bearing contexts must only be shared between repositories using the
// same DB: context keys are shared across all SqlRepo instances, so a repository
// using another DB would execute queries against the resources in the context.
package scop
