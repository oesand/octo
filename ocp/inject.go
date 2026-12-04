package ocp

import "github.com/oesand/octo"

// Inject returns an Injector that registers provider for lazy resolution of R.
// The provider takes no dependencies.
func Inject[R any](provider func() R) Injector {
	return func(container *octo.Container) {
		octo.Inject(container, func(container *octo.Container) R {
			return provider()
		})
	}
}

// Inject1 returns an Injector that registers provider for lazy resolution of R.
// Its one dependency is obtained from the supplied getters in argument order.
func Inject1[P1 any, R any](
	getter1 octo.Provider[P1],
	provider func(P1) R,
) Injector {
	return func(container *octo.Container) {
		octo.Inject(container, func(container *octo.Container) R {
			return provider(getter1(container))
		})
	}
}

// InjectR1 returns an Injector that registers provider for lazy resolution of R.
// Its one dependency is resolved by type using octo.Resolve.
func InjectR1[P1 any, R any](
	provider func(P1) R,
) Injector {
	return func(container *octo.Container) {
		octo.Inject(container, func(container *octo.Container) R {
			return provider(octo.Resolve[P1](container))
		})
	}
}

// Inject2 returns an Injector that registers provider for lazy resolution of R.
// Its two dependencies are obtained from the supplied getters in argument order.
func Inject2[P1 any, P2 any, R any](
	getter1 octo.Provider[P1],
	getter2 octo.Provider[P2],
	provider func(P1, P2) R,
) Injector {
	return func(container *octo.Container) {
		octo.Inject(container, func(container *octo.Container) R {
			return provider(
				getter1(container),
				getter2(container),
			)
		})
	}
}

// InjectR2 returns an Injector that registers provider for lazy resolution of R.
// Its two dependencies are resolved by type using octo.Resolve.
func InjectR2[P1 any, P2 any, R any](
	provider func(P1, P2) R,
) Injector {
	return func(container *octo.Container) {
		octo.Inject(container, func(container *octo.Container) R {
			return provider(
				octo.Resolve[P1](container),
				octo.Resolve[P2](container),
			)
		})
	}
}

// Inject3 returns an Injector that registers provider for lazy resolution of R.
// Its three dependencies are obtained from the supplied getters in argument order.
func Inject3[P1 any, P2 any, P3 any, R any](
	getter1 octo.Provider[P1],
	getter2 octo.Provider[P2],
	getter3 octo.Provider[P3],
	provider func(P1, P2, P3) R,
) Injector {
	return func(container *octo.Container) {
		octo.Inject(container, func(container *octo.Container) R {
			return provider(
				getter1(container),
				getter2(container),
				getter3(container),
			)
		})
	}
}

// InjectR3 returns an Injector that registers provider for lazy resolution of R.
// Its three dependencies are resolved by type using octo.Resolve.
func InjectR3[P1 any, P2 any, P3 any, R any](
	provider func(P1, P2, P3) R,
) Injector {
	return func(container *octo.Container) {
		octo.Inject(container, func(container *octo.Container) R {
			return provider(
				octo.Resolve[P1](container),
				octo.Resolve[P2](container),
				octo.Resolve[P3](container),
			)
		})
	}
}

// Inject4 returns an Injector that registers provider for lazy resolution of R.
// Its four dependencies are obtained from the supplied getters in argument order.
func Inject4[P1 any, P2 any, P3 any, P4 any, R any](
	getter1 octo.Provider[P1],
	getter2 octo.Provider[P2],
	getter3 octo.Provider[P3],
	getter4 octo.Provider[P4],
	provider func(P1, P2, P3, P4) R,
) Injector {
	return func(container *octo.Container) {
		octo.Inject(container, func(container *octo.Container) R {
			return provider(
				getter1(container),
				getter2(container),
				getter3(container),
				getter4(container),
			)
		})
	}
}

// InjectR4 returns an Injector that registers provider for lazy resolution of R.
// Its four dependencies are resolved by type using octo.Resolve.
func InjectR4[P1 any, P2 any, P3 any, P4 any, R any](
	provider func(P1, P2, P3, P4) R,
) Injector {
	return func(container *octo.Container) {
		octo.Inject(container, func(container *octo.Container) R {
			return provider(
				octo.Resolve[P1](container),
				octo.Resolve[P2](container),
				octo.Resolve[P3](container),
				octo.Resolve[P4](container),
			)
		})
	}
}

// Inject5 returns an Injector that registers provider for lazy resolution of R.
// Its five dependencies are obtained from the supplied getters in argument order.
func Inject5[P1 any, P2 any, P3 any, P4 any, P5 any, R any](
	getter1 octo.Provider[P1],
	getter2 octo.Provider[P2],
	getter3 octo.Provider[P3],
	getter4 octo.Provider[P4],
	getter5 octo.Provider[P5],
	provider func(P1, P2, P3, P4, P5) R,
) Injector {
	return func(container *octo.Container) {
		octo.Inject(container, func(container *octo.Container) R {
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

// InjectR5 returns an Injector that registers provider for lazy resolution of R.
// Its five dependencies are resolved by type using octo.Resolve.
func InjectR5[P1 any, P2 any, P3 any, P4 any, P5 any, R any](
	provider func(P1, P2, P3, P4, P5) R,
) Injector {
	return func(container *octo.Container) {
		octo.Inject(container, func(container *octo.Container) R {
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

// Inject6 returns an Injector that registers provider for lazy resolution of R.
// Its six dependencies are obtained from the supplied getters in argument order.
func Inject6[P1 any, P2 any, P3 any, P4 any, P5 any, P6 any, R any](
	getter1 octo.Provider[P1],
	getter2 octo.Provider[P2],
	getter3 octo.Provider[P3],
	getter4 octo.Provider[P4],
	getter5 octo.Provider[P5],
	getter6 octo.Provider[P6],
	provider func(P1, P2, P3, P4, P5, P6) R,
) Injector {
	return func(container *octo.Container) {
		octo.Inject(container, func(container *octo.Container) R {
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

// InjectR6 returns an Injector that registers provider for lazy resolution of R.
// Its six dependencies are resolved by type using octo.Resolve.
func InjectR6[P1 any, P2 any, P3 any, P4 any, P5 any, P6 any, R any](
	provider func(P1, P2, P3, P4, P5, P6) R,
) Injector {
	return func(container *octo.Container) {
		octo.Inject(container, func(container *octo.Container) R {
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

// Inject7 returns an Injector that registers provider for lazy resolution of R.
// Its seven dependencies are obtained from the supplied getters in argument order.
func Inject7[P1 any, P2 any, P3 any, P4 any, P5 any, P6 any, P7 any, R any](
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
		octo.Inject(container, func(container *octo.Container) R {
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

// InjectR7 returns an Injector that registers provider for lazy resolution of R.
// Its seven dependencies are resolved by type using octo.Resolve.
func InjectR7[P1 any, P2 any, P3 any, P4 any, P5 any, P6 any, P7 any, R any](
	provider func(P1, P2, P3, P4, P5, P6, P7) R,
) Injector {
	return func(container *octo.Container) {
		octo.Inject(container, func(container *octo.Container) R {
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

// Inject8 returns an Injector that registers provider for lazy resolution of R.
// Its eight dependencies are obtained from the supplied getters in argument order.
func Inject8[P1 any, P2 any, P3 any, P4 any, P5 any, P6 any, P7 any, P8 any, R any](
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
		octo.Inject(container, func(container *octo.Container) R {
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

// InjectR8 returns an Injector that registers provider for lazy resolution of R.
// Its eight dependencies are resolved by type using octo.Resolve.
func InjectR8[P1 any, P2 any, P3 any, P4 any, P5 any, P6 any, P7 any, P8 any, R any](
	provider func(P1, P2, P3, P4, P5, P6, P7, P8) R,
) Injector {
	return func(container *octo.Container) {
		octo.Inject(container, func(container *octo.Container) R {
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

// Inject9 returns an Injector that registers provider for lazy resolution of R.
// Its nine dependencies are obtained from the supplied getters in argument order.
func Inject9[P1 any, P2 any, P3 any, P4 any, P5 any, P6 any, P7 any, P8 any, P9 any, R any](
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
		octo.Inject(container, func(container *octo.Container) R {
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

// InjectR9 returns an Injector that registers provider for lazy resolution of R.
// Its nine dependencies are resolved by type using octo.Resolve.
func InjectR9[P1 any, P2 any, P3 any, P4 any, P5 any, P6 any, P7 any, P8 any, P9 any, R any](
	provider func(P1, P2, P3, P4, P5, P6, P7, P8, P9) R,
) Injector {
	return func(container *octo.Container) {
		octo.Inject(container, func(container *octo.Container) R {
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

// Inject10 returns an Injector that registers provider for lazy resolution of R.
// Its ten dependencies are obtained from the supplied getters in argument order.
func Inject10[P1 any, P2 any, P3 any, P4 any, P5 any, P6 any, P7 any, P8 any, P9 any, P10 any, R any](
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
		octo.Inject(container, func(container *octo.Container) R {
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

// InjectR10 returns an Injector that registers provider for lazy resolution of R.
// Its ten dependencies are resolved by type using octo.Resolve.
func InjectR10[P1 any, P2 any, P3 any, P4 any, P5 any, P6 any, P7 any, P8 any, P9 any, P10 any, R any](
	provider func(P1, P2, P3, P4, P5, P6, P7, P8, P9, P10) R,
) Injector {
	return func(container *octo.Container) {
		octo.Inject(container, func(container *octo.Container) R {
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
