package mediator_test

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/oesand/octo"
	"github.com/oesand/octo/mediator"
)

type publishTestHandler func(context.Context, EventX) error

func (h publishTestHandler) Notification(ctx context.Context, event EventX) error {
	return h(ctx, event)
}

func TestPublish_LateResultAfterReturn(t *testing.T) {
	for _, reason := range []string{"cancel", "handler error"} {
		t.Run(reason, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				container := octo.New()
				started, release := make(chan struct{}), make(chan struct{})
				octo.InjectValue(container, publishTestHandler(func(context.Context, EventX) error {
					close(started)
					<-release
					return nil
				}))
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				want := error(context.Canceled)
				if reason == "cancel" {
					go func() {
						<-started
						cancel()
					}()
				} else {
					want = errors.New("handler failed")
					octo.InjectValue(container, publishTestHandler(func(context.Context, EventX) error {
						<-started
						return want
					}))
				}

				mediator.Inject(container)
				err := mediator.Publish(octo.Resolve[*mediator.Manager](container), ctx, EventX{})
				// The slow handler finishes only after Publish has returned.
				close(release)
				synctest.Wait()
				if !errors.Is(err, want) {
					t.Fatalf("expected %v, got %v", want, err)
				}
			})
		})
	}
}

type EventX struct {
	Name string
}

func TestPublish_InterfaceHandler(t *testing.T) {
	for _, wantErr := range []error{nil, errors.New("handler failed")} {
		t.Run(fmt.Sprint(wantErr), func(t *testing.T) {
			container := octo.New()
			var calls atomic.Int32
			event := EventX{Name: "interface"}
			octo.InjectValue[mediator.EventHandler[EventX]](container,
				publishTestHandler(func(_ context.Context, got EventX) error {
					calls.Add(1)
					if got != event {
						t.Errorf("expected event %v, got %v", event, got)
					}
					return wantErr
				}))

			mediator.Inject(container)
			err := mediator.Publish(octo.Resolve[*mediator.Manager](container), context.Background(), event)
			if !errors.Is(err, wantErr) {
				t.Fatalf("expected error %v, got %v", wantErr, err)
			}
			if got := calls.Load(); got != 1 {
				t.Fatalf("expected one handler call, got %d", got)
			}
		})
	}
}

type EventHandlerX struct {
	Called atomic.Bool
}

func (h *EventHandlerX) Notification(ctx context.Context, e EventX) error {
	h.Called.Store(true)
	return nil
}

type BlockHandler struct {
	Called atomic.Bool
}

func (h *BlockHandler) Notification(ctx context.Context, e EventX) error {
	h.Called.Store(true)
	time.Sleep(1 * time.Second)
	return nil
}

func TestPublish_SingleHandler(t *testing.T) {
	container := octo.New()
	h1 := &EventHandlerX{}
	octo.InjectValue(container, h1)
	mediator.Inject(container)
	manager := octo.Resolve[*mediator.Manager](container)

	ev := EventX{Name: "test"}
	err := mediator.Publish(manager, context.Background(), ev)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !h1.Called.Load() {
		t.Fatal("expected both handlers called")
	}
}

func TestPublish_MultipleHandlers(t *testing.T) {
	container := octo.New()
	h1, h2 := &EventHandlerX{}, &EventHandlerX{}
	octo.InjectValue(container, h1)
	octo.InjectValue(container, h2)
	mediator.Inject(container)
	manager := octo.Resolve[*mediator.Manager](container)

	err := mediator.Publish(manager, context.Background(), EventX{"multi"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !h1.Called.Load() || !h2.Called.Load() {
		t.Fatal("expected both handlers called")
	}
}

func TestPublish_MultipleHandlersCancelled(t *testing.T) {
	container := octo.New()
	h1, h2 := &BlockHandler{}, &EventHandlerX{}
	octo.InjectValue(container, h1)
	octo.InjectValue(container, h2)
	mediator.Inject(container)
	manager := octo.Resolve[*mediator.Manager](container)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	err := mediator.Publish(manager, ctx, EventX{"multi"})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("unexpected error: %v", err)
	}

	if !h1.Called.Load() || !h2.Called.Load() {
		t.Fatal("expected both handlers called")
	}
}
