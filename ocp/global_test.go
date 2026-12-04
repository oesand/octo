package ocp_test

import (
	"crypto/rand"
	"reflect"
	"testing"

	"github.com/oesand/octo"
	"github.com/oesand/octo/ocp"
)

func TestResolveNamed(t *testing.T) {
	getter := ocp.ResolveNamed[string]("selected")
	for _, value := range []string{"first", "second"} {
		container := octo.New()
		octo.InjectValue(container, "default")
		octo.InjectNamedValue(container, "selected", value)
		if got := getter(container); got != value {
			t.Fatalf("got %q, want %q", got, value)
		}
	}
}

func TestResolveNamedMissing(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for missing registration")
		}
	}()
	ocp.ResolveNamed[string]("missing")(octo.New())
}

func TestCollect(t *testing.T) {
	container := octo.New()
	var order []int
	collected := ocp.Collect(
		func(c *octo.Container) {
			if c != container {
				t.Fatal("wrong container")
			}
			order = append(order, 1)
			octo.InjectValue(c, "registered")
		},
		func(c *octo.Container) {
			if got := octo.Resolve[string](c); got != "registered" {
				t.Fatal(got)
			}
			order = append(order, 2)
		},
	)
	if len(order) != 0 {
		t.Fatal("injectors ran before Collect was applied")
	}
	collected(container)
	if !reflect.DeepEqual(order, []int{1, 2}) {
		t.Fatalf("unexpected order: %v", order)
	}
	ocp.Collect()(container)
}

func TestCollectGroup(t *testing.T) {
	// A unique name keeps repeated test runs independent of the global registry.
	group := t.Name() + rand.Text()
	container := octo.New()
	var order []int
	ocp.CollectGroup(group, func(c *octo.Container) {
		if c != container {
			t.Fatal("wrong container")
		}
		order = append(order, 1)
		octo.InjectValue(c, "registered")
	})
	ocp.CollectGroup(group, func(c *octo.Container) {
		if got := octo.Resolve[string](c); got != "registered" {
			t.Fatal(got)
		}
		order = append(order, 2)
	})
	if len(order) != 0 {
		t.Fatal("group ran during registration")
	}
	if got := ocp.InjectGroup(container, group); got != 2 {
		t.Fatalf("count = %d, want 2", got)
	}
	if !reflect.DeepEqual(order, []int{1, 2}) {
		t.Fatalf("unexpected order: %v", order)
	}
	if got := ocp.InjectGroup(container, group); got != 2 {
		t.Fatalf("repeat count = %d, want 2", got)
	}
	if !reflect.DeepEqual(order, []int{1, 2, 1, 2}) {
		t.Fatalf("unexpected repeated order: %v", order)
	}
}

func TestInjectGroupEmpty(t *testing.T) {
	group := t.Name() + rand.Text()
	container := octo.New()
	if got := ocp.InjectGroup(container, group); got != 0 {
		t.Fatalf("missing group count = %d", got)
	}
	ocp.CollectGroup(group)
	if got := ocp.InjectGroup(container, group); got != 0 {
		t.Fatalf("empty group count = %d", got)
	}
}
