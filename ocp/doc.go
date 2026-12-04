// Package ocp composes Octo dependency registrations without code generation.
// It adapts constructors into Injector functions that can be applied directly to
// a container, combined with Collect, or registered in a global group.
//
// # Registering constructors
//
// Creating an Injector does not register or construct anything. Apply it to a
// container to register its provider. Octo calls the provider when its result is
// first resolved and caches that result within the container.
//
// For example, given these application types and constructors:
//
//	type Config struct{ Address string }
//	type Service struct{ Config *Config }
//
//	func NewConfig() *Config {
//		return &Config{Address: "localhost:8080"}
//	}
//
//	func NewService(cfg *Config) *Service {
//		return &Service{Config: cfg}
//	}
//
// Register and resolve them with:
//
//	container := octo.New()
//	ocp.Collect(
//		ocp.Inject(NewConfig),
//		ocp.InjectR1(NewService),
//	)(container)
//	service := octo.Resolve[*Service](container)
//
// These examples use the github.com/oesand/octo and
// github.com/oesand/octo/ocp imports.
//
// # Choosing dependency providers
//
// Inject accepts a constructor with no arguments. Inject1 through Inject10
// accept one getter per constructor argument, followed by the constructor.
// Each getter receives the container and supplies its corresponding argument.
// Getters run in argument order when the result is first resolved.
//
//	ocp.Inject1(octo.Resolve[*Config], NewService)(container)
//
// InjectR1 through InjectR10 accept only the constructor and resolve each
// argument by type using octo.Resolve. The numeric suffix is the number of
// constructor arguments. Constructors return one value; there is no special
// handling for constructors returning a value and an error.
//
// # Named registrations
//
// InjectNamed1 through InjectNamed10 and InjectNamedR1 through InjectNamedR10
// work like their unnamed counterparts, with a registration name as the first
// argument. The name applies to the result, not to its dependencies.
// InjectNamedR variants still resolve dependencies by type without a name.
//
// To select a named dependency, use ResolveNamed as a getter:
//
//	ocp.Collect(
//		ocp.InjectNamed("primary", func(c *octo.Container) *Config {
//			return &Config{Address: "primary:8080"}
//		}),
//		ocp.InjectNamed1("api", ocp.ResolveNamed[*Config]("primary"), NewService),
//	)(container)
//	service := octo.ResolveNamed[*Service](container, "api")
//
// Unlike Inject, the unnumbered InjectNamed accepts an octo.Provider, whose
// argument is the container. ResolveNamed returns such a provider for a named
// dependency; it does not resolve anything until called.
//
// # Composing registrations
//
// Collect returns an Injector that executes its inputs in order. Collections
// can be nested and reused with different containers. An empty collection does
// nothing.
//
// CollectGroup appends injectors to a process-wide group. It can be called from
// a package-level variable declaration to collect registrations across packages:
//
//	var _ = ocp.CollectGroup("app",
//		ocp.Inject(NewConfig),
//		ocp.InjectR1(NewService),
//	)
//
// Apply the group when initializing the application:
//
//	container := octo.New()
//	count := ocp.InjectGroup(container, "app")
//
// InjectGroup executes registrations in collection order and returns the number
// of executed injectors. A missing or empty group returns zero. Calling it again
// repeats the registrations; it does not consume the group or replace existing
// registrations. Only imported packages contribute their package-level groups.
// Group collection and lookup are not synchronized; finish collecting groups
// before accessing them concurrently.
//
// # Resolution behavior
//
// Registration alone does not validate dependencies. Missing dependencies panic
// when resolved. Keep dependency graphs acyclic: Octo does not detect cycles,
// and resolving a cycle can deadlock. Passing nil as a container uses
// octo.DefaultContainer, following the underlying Octo registration and
// resolution functions.
package ocp
