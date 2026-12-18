// Type inference: where the compiler finds the type arguments.
package main

import "fmt"

type Number interface{ ~int | ~float64 }

// Scale returns the caller's own slice type S, thanks to the constraint ~[]E.
func Scale[S ~[]E, E Number](s S, k E) S {
	out := make(S, len(s))
	for i, v := range s {
		out[i] = v * k
	}
	return out
}

type Path []float64

func (p Path) Len() int { return len(p) }

func Double[T Number](x T) T { return x * 2 }

type Op struct {
	Name string
	F    func(int) int
}

func main() {
	q := Scale(Path{1, 2.5}, 2) // S = Path from the argument, E = float64 from ~[]E
	fmt.Printf("%T %v %d\n", q, q, q.Len())

	// The target's function type supplies T, in any assignment context.
	var f func(float64) float64 = Double         // variable declaration
	op := Op{"double", Double}                   // struct field in a literal
	ops := map[string]func(int) int{"d": Double} // map element
	fmt.Println(f(1.25), op.F(4), ops["d"](5))
}
