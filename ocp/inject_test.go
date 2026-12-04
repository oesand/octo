package ocp_test

import (
	"reflect"
	"testing"

	"github.com/oesand/octo"
	"github.com/oesand/octo/ocp"
)

type dependency1 int
type dependency2 int
type dependency3 int
type dependency4 int
type dependency5 int
type dependency6 int
type dependency7 int
type dependency8 int
type dependency9 int
type dependency10 int

func TestInjectors(t *testing.T) {
	cases := []struct {
		name  string
		named bool
		build func(*int) ocp.Injector
		want  []int
	}{
		{"Inject", false, func(calls *int) ocp.Injector {
			return ocp.Inject(func() []int { *calls++; return []int{42} })
		}, []int{42}},
		{"InjectNamed", true, func(calls *int) ocp.Injector {
			return ocp.InjectNamed("result", func(container *octo.Container) []int {
				*calls++
				return []int{int(octo.Resolve[dependency1](container))}
			})
		}, []int{-1}},
		{"Inject1", false, func(calls *int) ocp.Injector {
			return ocp.Inject1(ocp.ResolveNamed[dependency1]("dependency"), func(p1 dependency1) []int { *calls++; return []int{int(p1)} })
		}, []int{1}},
		{"InjectR1", false, func(calls *int) ocp.Injector {
			return ocp.InjectR1(func(p1 dependency1) []int { *calls++; return []int{int(p1)} })
		}, []int{-1}},
		{"InjectNamed1", true, func(calls *int) ocp.Injector {
			return ocp.InjectNamed1("result", ocp.ResolveNamed[dependency1]("dependency"), func(p1 dependency1) []int { *calls++; return []int{int(p1)} })
		}, []int{1}},
		{"InjectNamedR1", true, func(calls *int) ocp.Injector {
			return ocp.InjectNamedR1("result", func(p1 dependency1) []int { *calls++; return []int{int(p1)} })
		}, []int{-1}},
		{"Inject2", false, func(calls *int) ocp.Injector {
			return ocp.Inject2(ocp.ResolveNamed[dependency1]("dependency"), ocp.ResolveNamed[dependency2]("dependency"), func(p1 dependency1, p2 dependency2) []int { *calls++; return []int{int(p1), int(p2)} })
		}, []int{1, 2}},
		{"InjectR2", false, func(calls *int) ocp.Injector {
			return ocp.InjectR2(func(p1 dependency1, p2 dependency2) []int { *calls++; return []int{int(p1), int(p2)} })
		}, []int{-1, -2}},
		{"InjectNamed2", true, func(calls *int) ocp.Injector {
			return ocp.InjectNamed2("result", ocp.ResolveNamed[dependency1]("dependency"), ocp.ResolveNamed[dependency2]("dependency"), func(p1 dependency1, p2 dependency2) []int { *calls++; return []int{int(p1), int(p2)} })
		}, []int{1, 2}},
		{"InjectNamedR2", true, func(calls *int) ocp.Injector {
			return ocp.InjectNamedR2("result", func(p1 dependency1, p2 dependency2) []int { *calls++; return []int{int(p1), int(p2)} })
		}, []int{-1, -2}},
		{"Inject3", false, func(calls *int) ocp.Injector {
			return ocp.Inject3(ocp.ResolveNamed[dependency1]("dependency"), ocp.ResolveNamed[dependency2]("dependency"), ocp.ResolveNamed[dependency3]("dependency"), func(p1 dependency1, p2 dependency2, p3 dependency3) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3)}
			})
		}, []int{1, 2, 3}},
		{"InjectR3", false, func(calls *int) ocp.Injector {
			return ocp.InjectR3(func(p1 dependency1, p2 dependency2, p3 dependency3) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3)}
			})
		}, []int{-1, -2, -3}},
		{"InjectNamed3", true, func(calls *int) ocp.Injector {
			return ocp.InjectNamed3("result", ocp.ResolveNamed[dependency1]("dependency"), ocp.ResolveNamed[dependency2]("dependency"), ocp.ResolveNamed[dependency3]("dependency"), func(p1 dependency1, p2 dependency2, p3 dependency3) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3)}
			})
		}, []int{1, 2, 3}},
		{"InjectNamedR3", true, func(calls *int) ocp.Injector {
			return ocp.InjectNamedR3("result", func(p1 dependency1, p2 dependency2, p3 dependency3) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3)}
			})
		}, []int{-1, -2, -3}},
		{"Inject4", false, func(calls *int) ocp.Injector {
			return ocp.Inject4(ocp.ResolveNamed[dependency1]("dependency"), ocp.ResolveNamed[dependency2]("dependency"), ocp.ResolveNamed[dependency3]("dependency"), ocp.ResolveNamed[dependency4]("dependency"), func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4)}
			})
		}, []int{1, 2, 3, 4}},
		{"InjectR4", false, func(calls *int) ocp.Injector {
			return ocp.InjectR4(func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4)}
			})
		}, []int{-1, -2, -3, -4}},
		{"InjectNamed4", true, func(calls *int) ocp.Injector {
			return ocp.InjectNamed4("result", ocp.ResolveNamed[dependency1]("dependency"), ocp.ResolveNamed[dependency2]("dependency"), ocp.ResolveNamed[dependency3]("dependency"), ocp.ResolveNamed[dependency4]("dependency"), func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4)}
			})
		}, []int{1, 2, 3, 4}},
		{"InjectNamedR4", true, func(calls *int) ocp.Injector {
			return ocp.InjectNamedR4("result", func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4)}
			})
		}, []int{-1, -2, -3, -4}},
		{"Inject5", false, func(calls *int) ocp.Injector {
			return ocp.Inject5(ocp.ResolveNamed[dependency1]("dependency"), ocp.ResolveNamed[dependency2]("dependency"), ocp.ResolveNamed[dependency3]("dependency"), ocp.ResolveNamed[dependency4]("dependency"), ocp.ResolveNamed[dependency5]("dependency"), func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5)}
			})
		}, []int{1, 2, 3, 4, 5}},
		{"InjectR5", false, func(calls *int) ocp.Injector {
			return ocp.InjectR5(func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5)}
			})
		}, []int{-1, -2, -3, -4, -5}},
		{"InjectNamed5", true, func(calls *int) ocp.Injector {
			return ocp.InjectNamed5("result", ocp.ResolveNamed[dependency1]("dependency"), ocp.ResolveNamed[dependency2]("dependency"), ocp.ResolveNamed[dependency3]("dependency"), ocp.ResolveNamed[dependency4]("dependency"), ocp.ResolveNamed[dependency5]("dependency"), func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5)}
			})
		}, []int{1, 2, 3, 4, 5}},
		{"InjectNamedR5", true, func(calls *int) ocp.Injector {
			return ocp.InjectNamedR5("result", func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5)}
			})
		}, []int{-1, -2, -3, -4, -5}},
		{"Inject6", false, func(calls *int) ocp.Injector {
			return ocp.Inject6(ocp.ResolveNamed[dependency1]("dependency"), ocp.ResolveNamed[dependency2]("dependency"), ocp.ResolveNamed[dependency3]("dependency"), ocp.ResolveNamed[dependency4]("dependency"), ocp.ResolveNamed[dependency5]("dependency"), ocp.ResolveNamed[dependency6]("dependency"), func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5, p6 dependency6) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5), int(p6)}
			})
		}, []int{1, 2, 3, 4, 5, 6}},
		{"InjectR6", false, func(calls *int) ocp.Injector {
			return ocp.InjectR6(func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5, p6 dependency6) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5), int(p6)}
			})
		}, []int{-1, -2, -3, -4, -5, -6}},
		{"InjectNamed6", true, func(calls *int) ocp.Injector {
			return ocp.InjectNamed6("result", ocp.ResolveNamed[dependency1]("dependency"), ocp.ResolveNamed[dependency2]("dependency"), ocp.ResolveNamed[dependency3]("dependency"), ocp.ResolveNamed[dependency4]("dependency"), ocp.ResolveNamed[dependency5]("dependency"), ocp.ResolveNamed[dependency6]("dependency"), func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5, p6 dependency6) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5), int(p6)}
			})
		}, []int{1, 2, 3, 4, 5, 6}},
		{"InjectNamedR6", true, func(calls *int) ocp.Injector {
			return ocp.InjectNamedR6("result", func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5, p6 dependency6) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5), int(p6)}
			})
		}, []int{-1, -2, -3, -4, -5, -6}},
		{"Inject7", false, func(calls *int) ocp.Injector {
			return ocp.Inject7(ocp.ResolveNamed[dependency1]("dependency"), ocp.ResolveNamed[dependency2]("dependency"), ocp.ResolveNamed[dependency3]("dependency"), ocp.ResolveNamed[dependency4]("dependency"), ocp.ResolveNamed[dependency5]("dependency"), ocp.ResolveNamed[dependency6]("dependency"), ocp.ResolveNamed[dependency7]("dependency"), func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5, p6 dependency6, p7 dependency7) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5), int(p6), int(p7)}
			})
		}, []int{1, 2, 3, 4, 5, 6, 7}},
		{"InjectR7", false, func(calls *int) ocp.Injector {
			return ocp.InjectR7(func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5, p6 dependency6, p7 dependency7) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5), int(p6), int(p7)}
			})
		}, []int{-1, -2, -3, -4, -5, -6, -7}},
		{"InjectNamed7", true, func(calls *int) ocp.Injector {
			return ocp.InjectNamed7("result", ocp.ResolveNamed[dependency1]("dependency"), ocp.ResolveNamed[dependency2]("dependency"), ocp.ResolveNamed[dependency3]("dependency"), ocp.ResolveNamed[dependency4]("dependency"), ocp.ResolveNamed[dependency5]("dependency"), ocp.ResolveNamed[dependency6]("dependency"), ocp.ResolveNamed[dependency7]("dependency"), func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5, p6 dependency6, p7 dependency7) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5), int(p6), int(p7)}
			})
		}, []int{1, 2, 3, 4, 5, 6, 7}},
		{"InjectNamedR7", true, func(calls *int) ocp.Injector {
			return ocp.InjectNamedR7("result", func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5, p6 dependency6, p7 dependency7) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5), int(p6), int(p7)}
			})
		}, []int{-1, -2, -3, -4, -5, -6, -7}},
		{"Inject8", false, func(calls *int) ocp.Injector {
			return ocp.Inject8(ocp.ResolveNamed[dependency1]("dependency"), ocp.ResolveNamed[dependency2]("dependency"), ocp.ResolveNamed[dependency3]("dependency"), ocp.ResolveNamed[dependency4]("dependency"), ocp.ResolveNamed[dependency5]("dependency"), ocp.ResolveNamed[dependency6]("dependency"), ocp.ResolveNamed[dependency7]("dependency"), ocp.ResolveNamed[dependency8]("dependency"), func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5, p6 dependency6, p7 dependency7, p8 dependency8) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5), int(p6), int(p7), int(p8)}
			})
		}, []int{1, 2, 3, 4, 5, 6, 7, 8}},
		{"InjectR8", false, func(calls *int) ocp.Injector {
			return ocp.InjectR8(func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5, p6 dependency6, p7 dependency7, p8 dependency8) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5), int(p6), int(p7), int(p8)}
			})
		}, []int{-1, -2, -3, -4, -5, -6, -7, -8}},
		{"InjectNamed8", true, func(calls *int) ocp.Injector {
			return ocp.InjectNamed8("result", ocp.ResolveNamed[dependency1]("dependency"), ocp.ResolveNamed[dependency2]("dependency"), ocp.ResolveNamed[dependency3]("dependency"), ocp.ResolveNamed[dependency4]("dependency"), ocp.ResolveNamed[dependency5]("dependency"), ocp.ResolveNamed[dependency6]("dependency"), ocp.ResolveNamed[dependency7]("dependency"), ocp.ResolveNamed[dependency8]("dependency"), func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5, p6 dependency6, p7 dependency7, p8 dependency8) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5), int(p6), int(p7), int(p8)}
			})
		}, []int{1, 2, 3, 4, 5, 6, 7, 8}},
		{"InjectNamedR8", true, func(calls *int) ocp.Injector {
			return ocp.InjectNamedR8("result", func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5, p6 dependency6, p7 dependency7, p8 dependency8) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5), int(p6), int(p7), int(p8)}
			})
		}, []int{-1, -2, -3, -4, -5, -6, -7, -8}},
		{"Inject9", false, func(calls *int) ocp.Injector {
			return ocp.Inject9(ocp.ResolveNamed[dependency1]("dependency"), ocp.ResolveNamed[dependency2]("dependency"), ocp.ResolveNamed[dependency3]("dependency"), ocp.ResolveNamed[dependency4]("dependency"), ocp.ResolveNamed[dependency5]("dependency"), ocp.ResolveNamed[dependency6]("dependency"), ocp.ResolveNamed[dependency7]("dependency"), ocp.ResolveNamed[dependency8]("dependency"), ocp.ResolveNamed[dependency9]("dependency"), func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5, p6 dependency6, p7 dependency7, p8 dependency8, p9 dependency9) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5), int(p6), int(p7), int(p8), int(p9)}
			})
		}, []int{1, 2, 3, 4, 5, 6, 7, 8, 9}},
		{"InjectR9", false, func(calls *int) ocp.Injector {
			return ocp.InjectR9(func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5, p6 dependency6, p7 dependency7, p8 dependency8, p9 dependency9) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5), int(p6), int(p7), int(p8), int(p9)}
			})
		}, []int{-1, -2, -3, -4, -5, -6, -7, -8, -9}},
		{"InjectNamed9", true, func(calls *int) ocp.Injector {
			return ocp.InjectNamed9("result", ocp.ResolveNamed[dependency1]("dependency"), ocp.ResolveNamed[dependency2]("dependency"), ocp.ResolveNamed[dependency3]("dependency"), ocp.ResolveNamed[dependency4]("dependency"), ocp.ResolveNamed[dependency5]("dependency"), ocp.ResolveNamed[dependency6]("dependency"), ocp.ResolveNamed[dependency7]("dependency"), ocp.ResolveNamed[dependency8]("dependency"), ocp.ResolveNamed[dependency9]("dependency"), func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5, p6 dependency6, p7 dependency7, p8 dependency8, p9 dependency9) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5), int(p6), int(p7), int(p8), int(p9)}
			})
		}, []int{1, 2, 3, 4, 5, 6, 7, 8, 9}},
		{"InjectNamedR9", true, func(calls *int) ocp.Injector {
			return ocp.InjectNamedR9("result", func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5, p6 dependency6, p7 dependency7, p8 dependency8, p9 dependency9) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5), int(p6), int(p7), int(p8), int(p9)}
			})
		}, []int{-1, -2, -3, -4, -5, -6, -7, -8, -9}},
		{"Inject10", false, func(calls *int) ocp.Injector {
			return ocp.Inject10(ocp.ResolveNamed[dependency1]("dependency"), ocp.ResolveNamed[dependency2]("dependency"), ocp.ResolveNamed[dependency3]("dependency"), ocp.ResolveNamed[dependency4]("dependency"), ocp.ResolveNamed[dependency5]("dependency"), ocp.ResolveNamed[dependency6]("dependency"), ocp.ResolveNamed[dependency7]("dependency"), ocp.ResolveNamed[dependency8]("dependency"), ocp.ResolveNamed[dependency9]("dependency"), ocp.ResolveNamed[dependency10]("dependency"), func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5, p6 dependency6, p7 dependency7, p8 dependency8, p9 dependency9, p10 dependency10) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5), int(p6), int(p7), int(p8), int(p9), int(p10)}
			})
		}, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}},
		{"InjectR10", false, func(calls *int) ocp.Injector {
			return ocp.InjectR10(func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5, p6 dependency6, p7 dependency7, p8 dependency8, p9 dependency9, p10 dependency10) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5), int(p6), int(p7), int(p8), int(p9), int(p10)}
			})
		}, []int{-1, -2, -3, -4, -5, -6, -7, -8, -9, -10}},
		{"InjectNamed10", true, func(calls *int) ocp.Injector {
			return ocp.InjectNamed10("result", ocp.ResolveNamed[dependency1]("dependency"), ocp.ResolveNamed[dependency2]("dependency"), ocp.ResolveNamed[dependency3]("dependency"), ocp.ResolveNamed[dependency4]("dependency"), ocp.ResolveNamed[dependency5]("dependency"), ocp.ResolveNamed[dependency6]("dependency"), ocp.ResolveNamed[dependency7]("dependency"), ocp.ResolveNamed[dependency8]("dependency"), ocp.ResolveNamed[dependency9]("dependency"), ocp.ResolveNamed[dependency10]("dependency"), func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5, p6 dependency6, p7 dependency7, p8 dependency8, p9 dependency9, p10 dependency10) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5), int(p6), int(p7), int(p8), int(p9), int(p10)}
			})
		}, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}},
		{"InjectNamedR10", true, func(calls *int) ocp.Injector {
			return ocp.InjectNamedR10("result", func(p1 dependency1, p2 dependency2, p3 dependency3, p4 dependency4, p5 dependency5, p6 dependency6, p7 dependency7, p8 dependency8, p9 dependency9, p10 dependency10) []int {
				*calls++
				return []int{int(p1), int(p2), int(p3), int(p4), int(p5), int(p6), int(p7), int(p8), int(p9), int(p10)}
			})
		}, []int{-1, -2, -3, -4, -5, -6, -7, -8, -9, -10}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			container := octo.New()
			octo.InjectValue(container, dependency1(-1))
			octo.InjectNamedValue(container, "dependency", dependency1(1))
			octo.InjectValue(container, dependency2(-2))
			octo.InjectNamedValue(container, "dependency", dependency2(2))
			octo.InjectValue(container, dependency3(-3))
			octo.InjectNamedValue(container, "dependency", dependency3(3))
			octo.InjectValue(container, dependency4(-4))
			octo.InjectNamedValue(container, "dependency", dependency4(4))
			octo.InjectValue(container, dependency5(-5))
			octo.InjectNamedValue(container, "dependency", dependency5(5))
			octo.InjectValue(container, dependency6(-6))
			octo.InjectNamedValue(container, "dependency", dependency6(6))
			octo.InjectValue(container, dependency7(-7))
			octo.InjectNamedValue(container, "dependency", dependency7(7))
			octo.InjectValue(container, dependency8(-8))
			octo.InjectNamedValue(container, "dependency", dependency8(8))
			octo.InjectValue(container, dependency9(-9))
			octo.InjectNamedValue(container, "dependency", dependency9(9))
			octo.InjectValue(container, dependency10(-10))
			octo.InjectNamedValue(container, "dependency", dependency10(10))

			// The named result must not accidentally resolve this earlier registration.
			if tc.named {
				octo.InjectNamedValue(container, "other", []int{99})
			}
			calls := 0
			tc.build(&calls)(container)
			if calls != 0 {
				t.Fatal("provider called before resolution")
			}
			name := ""
			if tc.named {
				name = "result"
			}
			for range 2 {
				if got := octo.ResolveNamed[[]int](container, name); !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("got %v, want %v", got, tc.want)
				}
			}
			if calls != 1 {
				t.Fatalf("provider called %d times, want 1", calls)
			}
		})
	}
}
