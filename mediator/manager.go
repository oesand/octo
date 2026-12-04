package mediator

import (
	"context"
	"reflect"
	"sync"

	"github.com/oesand/octo"
)

// Inject injects a Manager into the container if not already registered.
//
// Options will be applied in any case.
func Inject(container *octo.Container) *Manager {
	manager := octo.TryResolve[*Manager](container)
	if manager != nil {
		if manager.container == nil {
			panic("Manager cannot be injected manually")
		}
	} else {
		manager = &Manager{
			container: container,
		}
		octo.InjectValue(container, manager)
	}
	return manager
}

type handleEvent func(ctx context.Context, event any) error

type Manager struct {
	onceInit  sync.Once
	container *octo.Container
	handlers  map[reflect.Type][]handleEvent
}

func (m *Manager) ensureInit() {
	if m == nil {
		panic("Manager must not be nil")
	}
	if m.container == nil {
		panic("Manager cannot be injected manually, use Inject function")
	}
	m.onceInit.Do(m.doInit)
}

var (
	ctxType   = reflect.TypeFor[context.Context]()
	errorType = reflect.TypeFor[error]()
)

func (m *Manager) doInit() {
	if m.handlers == nil {
		m.handlers = make(map[reflect.Type][]handleEvent)
	}

	massHandlerType := reflect.TypeFor[MassEventHandler]()
	injects := octo.ResolveInjections(m.container)
	for decl := range injects {
		offset := 1 // Concrete methods include the receiver; interface methods do not.
		if decl.Type().Kind() == reflect.Interface {
			offset = 0
		}
		if method, ok := decl.Type().MethodByName("Notification"); ok &&
			method.Type.NumIn() == offset+2 && method.Type.In(offset).AssignableTo(ctxType) &&
			method.Type.NumOut() == 1 && method.Type.Out(0).AssignableTo(errorType) {

			eventType := method.Type.In(offset + 1)
			m.handlers[eventType] = append(m.handlers[eventType], func(ctx context.Context, event any) error {
				handler := reflect.ValueOf(decl.Value()).MethodByName("Notification")
				values := []reflect.Value{
					reflect.ValueOf(ctx),
					reflect.ValueOf(event),
				}
				err := handler.Call(values)[0].Interface()
				if err != nil {
					return err.(error)
				}
				return nil
			})
			continue
		}
		if decl.Type().Implements(massHandlerType) {
			handler := decl.Value().(MassEventHandler)
			for _, eventType := range handler.EventTypes() {
				m.handlers[eventType] = append(m.handlers[eventType], func(ctx context.Context, event any) error {
					return handler.Handle(ctx, event)
				})
			}
		}
	}
}
