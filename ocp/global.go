package ocp

import (
	"github.com/oesand/octo"
	"github.com/oesand/octo/internal"
)

// Injector registers providers or values in a container.
type Injector func(*octo.Container)

var groupedPack = map[string][]Injector{}

// ResolveNamed returns a provider that resolves T under name from its container.
// The returned provider panics if no matching registration exists.
func ResolveNamed[T any](name string) octo.Provider[T] {
	return func(container *octo.Container) T {
		return octo.ResolveNamed[T](container, name)
	}
}

// Collect combines injectors into one Injector, executing them in argument order.
// With no injectors, the returned Injector does nothing.
func Collect(injectors ...Injector) Injector {
	return func(container *octo.Container) {
		for _, injector := range injectors {
			injector(container)
		}
	}
}

// CollectGroup appends injectors to a global group in argument order.
// Registration is deferred until InjectGroup is called. The returned token allows
// CollectGroup to be used in a package-level variable declaration.
func CollectGroup(group string, injectors ...Injector) internal.Token {
	pack, has := groupedPack[group]
	if !has {
		pack = []Injector{}
	}

	pack = append(pack, injectors...)
	groupedPack[group] = pack

	return internal.Token{}
}

// InjectGroup executes the injectors registered under group in registration order.
// It returns the number of executed injectors, or zero if the group is absent.
func InjectGroup(container *octo.Container, group string) int {
	pack, has := groupedPack[group]
	if !has {
		return 0
	}

	for _, injector := range pack {
		injector(container)
	}

	return len(pack)
}
