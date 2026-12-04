// Package mediator dispatches typed requests and events to handlers registered
// in an Octo dependency container.
// Requests produce a response through one handler; events notify all handlers
// registered for the event's exact runtime type.
//
// # Initialization
//
// Register application handlers, then register and resolve the manager:
//
//	container := octo.New()
//	octo.InjectValue(container, &UserHandler{})
//	mediator.Inject(container)
//	manager := octo.Resolve[*mediator.Manager](container)
//
// Examples use the github.com/oesand/octo and
// github.com/oesand/octo/mediator imports, plus context where needed.
// Inject returns true for a new registration and false if a manager is already
// registered. Passing nil as the container uses octo.DefaultContainer.
// A manager must be created through Inject; using a nil manager or a manually
// constructed Manager with Send or Publish panics.
//
// The first Send or Publish initializes the event handler registry once. It
// scans a snapshot of container registrations and may construct event handlers
// by resolving their lazy providers. Register all event handlers before this
// first call: later registrations are not added to the manager's event registry.
// Avoid providers that call Send or Publish on the same manager during its
// initialization, since initialization is protected by sync.Once.
//
// # Requests
//
// A request declares its response type with a Returns method. The method is a
// type marker and is not called by Send:
//
//	type GetUser struct{ ID string }
//	type User struct{ Name string }
//
//	func (GetUser) Returns(User) {}
//
//	type UserHandler struct{}
//
//	func (*UserHandler) Request(ctx context.Context, req GetUser) (User, error) {
//		return User{Name: req.ID}, nil
//	}
//
// With UserHandler registered as above, execute the request with:
//
//	user, err := mediator.Send(manager, context.Background(), GetUser{ID: "alice"})
//
// Embedding mediator.Request[User] in GetUser is another way to satisfy the
// marker interface. Use Empty as the response type for commands without a
// response payload.
//
// Send resolves RequestHandler[TRequest, TResponse] from the container on every
// call and invokes Request synchronously. A concrete handler registration is
// sufficient if its type implements the interface. The first assignable
// registration is selected if several handlers match; a missing handler panics.
// The response and error are passed through unchanged. Cancellation is handled
// by the handler using the supplied context, not checked separately by Send.
//
// # Events
//
// Implement Notification for a specific event type and register the handler
// before the manager's first Send or Publish:
//
//	type UserCreated struct{ ID string }
//	type AuditHandler struct{}
//
//	func (*AuditHandler) Notification(ctx context.Context, event UserCreated) error {
//		return nil
//	}
//
//	// During application initialization:
//	octo.InjectValue(container, &AuditHandler{})
//	// Once initialization is complete:
//	err := mediator.Publish(manager, context.Background(), UserCreated{ID: "alice"})
//
// Handlers can be registered as concrete types or as EventHandler[TEvent]
// interfaces. Matching uses reflect.TypeOf(event): UserCreated and *UserCreated
// are different events, and an interface-typed Notification parameter does not
// subscribe to all concrete types implementing that interface.
//
// Publish starts every matching handler in its own goroutine, with no execution
// order guarantee. It waits for all handlers to succeed, or returns early on a
// received handler error or context cancellation. Errors are not aggregated.
// With no matching handlers it returns nil, even if the context is canceled.
// The derived context passed to handlers is canceled when Publish returns;
// already running handlers may continue if they do not cooperate with it.
// Handlers and shared event data must therefore be safe for concurrent use.
// Panics in handlers are not recovered.
//
// MassEventHandler supports multiple event types through EventTypes and Handle.
// EventTypes is read during initialization and must list the exact types to
// subscribe to, for example reflect.TypeFor[UserCreated](). If a registration
// has both a recognized Notification method and implements MassEventHandler,
// only Notification is used for that registration.
//
// # Event names
//
// AbsoluteEventName accepts a reflect.Type for a struct or pointers to a struct.
// It returns the pointer prefix followed by the package import path, a dot,
// and the type name, for example "*example.com/app/events.UserCreated".
// For a struct without a package path, only its name and pointer prefix are used.
// Other kinds panic; nil is not a valid input. Event dispatch itself uses types,
// not these names.
package mediator
