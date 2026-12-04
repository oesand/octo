package mediator_test

import (
	"context"
	"testing"

	"github.com/oesand/octo"
	"github.com/oesand/octo/mediator"
)

func TestInject_Singleton(t *testing.T) {
	container := octo.New()
	if !mediator.Inject(container) {
		t.Fatal("expected first registration to succeed")
	}
	m1 := octo.Resolve[*mediator.Manager](container)
	if mediator.Inject(container) {
		t.Fatal("expected duplicate registration to be skipped")
	}
	m2 := octo.Resolve[*mediator.Manager](container)

	if m1 != m2 {
		t.Fatal("expected same manager instance")
	}
}

func TestInject_ManualInject(t *testing.T) {
	container := octo.New()

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic when injecting manually created Manager")
		}
	}()

	octo.InjectValue(container, &mediator.Manager{})

	if mediator.Inject(container) {
		t.Fatal("expected existing manager to be preserved")
	}
	mediator.Publish(octo.Resolve[*mediator.Manager](container), context.Background(), EventX{})
}

func TestInject_DefaultContainer(t *testing.T) {
	t.Cleanup(func() {
		octo.CleanInjections(nil, func(octo.Declaration) bool { return true })
	})
	eventHandler := &EventHandlerX{}
	requestHandler := &TestRequestHandler{}
	octo.InjectValue(nil, eventHandler)
	octo.InjectValue(nil, requestHandler)

	if !mediator.Inject(nil) {
		t.Fatal("expected first registration to succeed")
	}
	manager := octo.Resolve[*mediator.Manager](nil)
	if mediator.Inject(&octo.DefaultContainer) {
		t.Fatal("expected duplicate registration to be skipped")
	}
	if got := octo.Resolve[*mediator.Manager](&octo.DefaultContainer); got != manager {
		t.Fatal("expected same manager for nil and DefaultContainer")
	}

	if err := mediator.Publish(manager, context.Background(), EventX{Name: "default"}); err != nil {
		t.Fatalf("unexpected publish error: %v", err)
	}
	if !eventHandler.Called.Load() {
		t.Fatal("expected default container event handler to be called")
	}
	response, err := mediator.Send(manager, context.Background(), TestRequest{Value: 3})
	if err != nil {
		t.Fatalf("unexpected request error: %v", err)
	}
	if response.Result != 6 || !requestHandler.Called.Load() {
		t.Fatalf("expected default container request handler to return 6, got %v", response)
	}
}
