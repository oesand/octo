package ocp

import "github.com/oesand/octo"

// InjectNamed returns an Injector that registers provider for lazy resolution of T under name.
// The provider receives the container when T is first resolved.
func InjectNamed[T any](name string, provider octo.Provider[T]) Injector {
	return func(container *octo.Container) {
		octo.InjectNamed(container, name, provider)
	}
}

// InjectNamed1 returns an Injector that registers provider for lazy resolution of R under name.
// Its one dependency is obtained from the supplied getters in argument order.
func InjectNamed1[P1 any, R any](
	name string,
	getter1 octo.Provider[P1],
	provider func(P1) R,
) Injector {
	return func(container *octo.Container) {
		octo.InjectNamed(container, name, func(container *octo.Container) R {
			return provider(getter1(container))
		})
	}
}

// InjectNamedR1 returns an Injector that registers provider for lazy resolution of R under name.
// Its one dependency is resolved by type using octo.Resolve.
func InjectNamedR1[P1 any, R any](
	name string,
	provider func(P1) R,
) Injector {
	return func(container *octo.Container) {
		octo.InjectNamed(container, name, func(container *octo.Container) R {
			return provider(octo.Resolve[P1](container))
		})
	}
}

// InjectNamed2 returns an Injector that registers provider for lazy resolution of R under name.
// Its two dependencies are obtained from the supplied getters in argument order.
func InjectNamed2[P1 any, P2 any, R any](
	name string,
	getter1 octo.Provider[P1],
	getter2 octo.Provider[P2],
	provider func(P1, P2) R,
) Injector {
	return func(container *octo.Container) {
		octo.InjectNamed(container, name, func(container *octo.Container) R {
			return provider(
				getter1(container),
				getter2(container),
			)
		})
	}
}

// InjectNamedR2 returns an Injector that registers provider for lazy resolution of R under name.
// Its two dependencies are resolved by type using octo.Resolve.
func InjectNamedR2[P1 any, P2 any, R any](
	name string,
	provider func(P1, P2) R,
) Injector {
	return func(container *octo.Container) {
		octo.InjectNamed(container, name, func(container *octo.Container) R {
			return provider(
				octo.Resolve[P1](container),
				octo.Resolve[P2](container),
			)
		})
	}
}

// InjectNamed3 returns an Injector that registers provider for lazy resolution of R under name.
// Its three dependencies are obtained from the supplied getters in argument order.
func InjectNamed3[P1 any, P2 any, P3 any, R any](
	name string,
	getter1 octo.Provider[P1],
	getter2 octo.Provider[P2],
	getter3 octo.Provider[P3],
	provider func(P1, P2, P3) R,
) Injector {
	return func(container *octo.Container) {
		octo.InjectNamed(container, name, func(container *octo.Container) R {
			return provider(
				getter1(container),
				getter2(container),
				getter3(container),
			)
		})
	}
}

// InjectNamedR3 returns an Injector that registers provider for lazy resolution of R under name.
// Its three dependencies are resolved by type using octo.Resolve.
func InjectNamedR3[P1 any, P2 any, P3 any, R any](
	name string,
	provider func(P1, P2, P3) R,
) Injector {
	return func(container *octo.Container) {
		octo.InjectNamed(container, name, func(container *octo.Container) R {
			return provider(
				octo.Resolve[P1](container),
				octo.Resolve[P2](container),
				octo.Resolve[P3](container),
			)
		})
	}
}

// InjectNamed4 returns an Injector that registers provider for lazy resolution of R under name.
// Its four dependencies are obtained from the supplied getters in argument order.
func InjectNamed4[P1 any, P2 any, P3 any, P4 any, R any](
	name string,
	getter1 octo.Provider[P1],
	getter2 octo.Provider[P2],
	getter3 octo.Provider[P3],
	getter4 octo.Provider[P4],
	provider func(P1, P2, P3, P4) R,
) Injector {
	return func(container *octo.Container) {
		octo.InjectNamed(container, name, func(container *octo.Container) R {
			return provider(
				getter1(container),
				getter2(container),
				getter3(container),
				getter4(container),
			)
		})
	}
}

// InjectNamedR4 returns an Injector that registers provider for lazy resolution of R under name.
// Its four dependencies are resolved by type using octo.Resolve.
func InjectNamedR4[P1 any, P2 any, P3 any, P4 any, R any](
	name string,
	provider func(P1, P2, P3, P4) R,
) Injector {
	return func(container *octo.Container) {
		octo.InjectNamed(container, name, func(container *octo.Container) R {
			return provider(
				octo.Resolve[P1](container),
				octo.Resolve[P2](container),
				octo.Resolve[P3](container),
				octo.Resolve[P4](container),
			)
		})
	}
}

// InjectNamed5 returns an Injector that registers provider for lazy resolution of R under name.
// Its five dependencies are obtained from the supplied getters in argument order.
func InjectNamed5[P1 any, P2 any, P3 any, P4 any, P5 any, R any](
	name string,
	getter1 octo.Provider[P1],
	getter2 octo.Provider[P2],
	getter3 octo.Provider[P3],
	getter4 octo.Provider[P4],
	getter5 octo.Provider[P5],
	provider func(P1, P2, P3, P4, P5) R,
) Injector {
	return func(container *octo.Container) {
		octo.InjectNamed(container, name, func(container *octo.Container) R {
			return provider(
				getter1(container),
				getter2(container),
				getter3(container),
				getter4(container),
				getter5(container),
			)
		})
	}
}

// InjectNamedR5 returns an Injector that registers provider for lazy resolution of R under name.
// Its five dependencies are resolved by type using octo.Resolve.
func InjectNamedR5[P1 any, P2 any, P3 any, P4 any, P5 any, R any](
	name string,
	provider func(P1, P2, P3, P4, P5) R,
) Injector {
	return func(container *octo.Container) {
		octo.InjectNamed(container, name, func(container *octo.Container) R {
			return provider(
				octo.Resolve[P1](container),
				octo.Resolve[P2](container),
				octo.Resolve[P3](container),
				octo.Resolve[P4](container),
				octo.Resolve[P5](container),
			)
		})
	}
}

// InjectNamed6 returns an Injector that registers provider for lazy resolution of R under name.
// Its six dependencies are obtained from the supplied getters in argument order.
func InjectNamed6[P1 any, P2 any, P3 any, P4 any, P5 any, P6 any, R any](
	name string,
	getter1 octo.Provider[P1],
	getter2 octo.Provider[P2],
	getter3 octo.Provider[P3],
	getter4 octo.Provider[P4],
	getter5 octo.Provider[P5],
	getter6 octo.Provider[P6],
	provider func(P1, P2, P3, P4, P5, P6) R,
) Injector {
	return func(container *octo.Container) {
		octo.InjectNamed(container, name, func(container *octo.Container) R {
			return provider(
				getter1(container),
				getter2(container),
				getter3(container),
				getter4(container),
				getter5(container),
				getter6(container),
			)
		})
	}
}

// InjectNamedR6 returns an Injector that registers provider for lazy resolution of R under name.
// Its six dependencies are resolved by type using octo.Resolve.
func InjectNamedR6[P1 any, P2 any, P3 any, P4 any, P5 any, P6 any, R any](
	name string,
	provider func(P1, P2, P3, P4, P5, P6) R,
) Injector {
	return func(container *octo.Container) {
		octo.InjectNamed(container, name, func(container *octo.Container) R {
			return provider(
				octo.Resolve[P1](container),
				octo.Resolve[P2](container),
				octo.Resolve[P3](container),
				octo.Resolve[P4](container),
				octo.Resolve[P5](container),
				octo.Resolve[P6](container),
			)
		})
	}
}

// InjectNamed7 returns an Injector that registers provider for lazy resolution of R under name.
// Its seven dependencies are obtained from the supplied getters in argument order.
func InjectNamed7[P1 any, P2 any, P3 any, P4 any, P5 any, P6 any, P7 any, R any](
	name string,
	getter1 octo.Provider[P1],
	getter2 octo.Provider[P2],
	getter3 octo.Provider[P3],
	getter4 octo.Provider[P4],
	getter5 octo.Provider[P5],
	getter6 octo.Provider[P6],
	getter7 octo.Provider[P7],
	provider func(P1, P2, P3, P4, P5, P6, P7) R,
) Injector {
	return func(container *octo.Container) {
		octo.InjectNamed(container, name, func(container *octo.Container) R {
			return provider(
				getter1(container),
				getter2(container),
				getter3(container),
				getter4(container),
				getter5(container),
				getter6(container),
				getter7(container),
			)
		})
	}
}

// InjectNamedR7 returns an Injector that registers provider for lazy resolution of R under name.
// Its seven dependencies are resolved by type using octo.Resolve.
func InjectNamedR7[P1 any, P2 any, P3 any, P4 any, P5 any, P6 any, P7 any, R any](
	name string,
	provider func(P1, P2, P3, P4, P5, P6, P7) R,
) Injector {
	return func(container *octo.Container) {
		octo.InjectNamed(container, name, func(container *octo.Container) R {
			return provider(
				octo.Resolve[P1](container),
				octo.Resolve[P2](container),
				octo.Resolve[P3](container),
				octo.Resolve[P4](container),
				octo.Resolve[P5](container),
				octo.Resolve[P6](container),
				octo.Resolve[P7](container),
			)
		})
	}
}

// InjectNamed8 returns an Injector that registers provider for lazy resolution of R under name.
// Its eight dependencies are obtained from the supplied getters in argument order.
func InjectNamed8[P1 any, P2 any, P3 any, P4 any, P5 any, P6 any, P7 any, P8 any, R any](
	name string,
	getter1 octo.Provider[P1],
	getter2 octo.Provider[P2],
	getter3 octo.Provider[P3],
	getter4 octo.Provider[P4],
	getter5 octo.Provider[P5],
	getter6 octo.Provider[P6],
	getter7 octo.Provider[P7],
	getter8 octo.Provider[P8],
	provider func(P1, P2, P3, P4, P5, P6, P7, P8) R,
) Injector {
	return func(container *octo.Container) {
		octo.InjectNamed(container, name, func(container *octo.Container) R {
			return provider(
				getter1(container),
				getter2(container),
				getter3(container),
				getter4(container),
				getter5(container),
				getter6(container),
				getter7(container),
				getter8(container),
			)
		})
	}
}

// InjectNamedR8 returns an Injector that registers provider for lazy resolution of R under name.
// Its eight dependencies are resolved by type using octo.Resolve.
func InjectNamedR8[P1 any, P2 any, P3 any, P4 any, P5 any, P6 any, P7 any, P8 any, R any](
	name string,
	provider func(P1, P2, P3, P4, P5, P6, P7, P8) R,
) Injector {
	return func(container *octo.Container) {
		octo.InjectNamed(container, name, func(container *octo.Container) R {
			return provider(
				octo.Resolve[P1](container),
				octo.Resolve[P2](container),
				octo.Resolve[P3](container),
				octo.Resolve[P4](container),
				octo.Resolve[P5](container),
				octo.Resolve[P6](container),
				octo.Resolve[P7](container),
				octo.Resolve[P8](container),
			)
		})
	}
}

// InjectNamed9 returns an Injector that registers provider for lazy resolution of R under name.
// Its nine dependencies are obtained from the supplied getters in argument order.
func InjectNamed9[P1 any, P2 any, P3 any, P4 any, P5 any, P6 any, P7 any, P8 any, P9 any, R any](
	name string,
	getter1 octo.Provider[P1],
	getter2 octo.Provider[P2],
	getter3 octo.Provider[P3],
	getter4 octo.Provider[P4],
	getter5 octo.Provider[P5],
	getter6 octo.Provider[P6],
	getter7 octo.Provider[P7],
	getter8 octo.Provider[P8],
	getter9 octo.Provider[P9],
	provider func(P1, P2, P3, P4, P5, P6, P7, P8, P9) R,
) Injector {
	return func(container *octo.Container) {
		octo.InjectNamed(container, name, func(container *octo.Container) R {
			return provider(
				getter1(container),
				getter2(container),
				getter3(container),
				getter4(container),
				getter5(container),
				getter6(container),
				getter7(container),
				getter8(container),
				getter9(container),
			)
		})
	}
}

// InjectNamedR9 returns an Injector that registers provider for lazy resolution of R under name.
// Its nine dependencies are resolved by type using octo.Resolve.
func InjectNamedR9[P1 any, P2 any, P3 any, P4 any, P5 any, P6 any, P7 any, P8 any, P9 any, R any](
	name string,
	provider func(P1, P2, P3, P4, P5, P6, P7, P8, P9) R,
) Injector {
	return func(container *octo.Container) {
		octo.InjectNamed(container, name, func(container *octo.Container) R {
			return provider(
				octo.Resolve[P1](container),
				octo.Resolve[P2](container),
				octo.Resolve[P3](container),
				octo.Resolve[P4](container),
				octo.Resolve[P5](container),
				octo.Resolve[P6](container),
				octo.Resolve[P7](container),
				octo.Resolve[P8](container),
				octo.Resolve[P9](container),
			)
		})
	}
}

// InjectNamed10 returns an Injector that registers provider for lazy resolution of R under name.
// Its ten dependencies are obtained from the supplied getters in argument order.
func InjectNamed10[P1 any, P2 any, P3 any, P4 any, P5 any, P6 any, P7 any, P8 any, P9 any, P10 any, R any](
	name string,
	getter1 octo.Provider[P1],
	getter2 octo.Provider[P2],
	getter3 octo.Provider[P3],
	getter4 octo.Provider[P4],
	getter5 octo.Provider[P5],
	getter6 octo.Provider[P6],
	getter7 octo.Provider[P7],
	getter8 octo.Provider[P8],
	getter9 octo.Provider[P9],
	getter10 octo.Provider[P10],
	provider func(P1, P2, P3, P4, P5, P6, P7, P8, P9, P10) R,
) Injector {
	return func(container *octo.Container) {
		octo.InjectNamed(container, name, func(container *octo.Container) R {
			return provider(
				getter1(container),
				getter2(container),
				getter3(container),
				getter4(container),
				getter5(container),
				getter6(container),
				getter7(container),
				getter8(container),
				getter9(container),
				getter10(container),
			)
		})
	}
}

// InjectNamedR10 returns an Injector that registers provider for lazy resolution of R under name.
// Its ten dependencies are resolved by type using octo.Resolve.
func InjectNamedR10[P1 any, P2 any, P3 any, P4 any, P5 any, P6 any, P7 any, P8 any, P9 any, P10 any, R any](
	name string,
	provider func(P1, P2, P3, P4, P5, P6, P7, P8, P9, P10) R,
) Injector {
	return func(container *octo.Container) {
		octo.InjectNamed(container, name, func(container *octo.Container) R {
			return provider(
				octo.Resolve[P1](container),
				octo.Resolve[P2](container),
				octo.Resolve[P3](container),
				octo.Resolve[P4](container),
				octo.Resolve[P5](container),
				octo.Resolve[P6](container),
				octo.Resolve[P7](container),
				octo.Resolve[P8](container),
				octo.Resolve[P9](container),
				octo.Resolve[P10](container),
			)
		})
	}
}
