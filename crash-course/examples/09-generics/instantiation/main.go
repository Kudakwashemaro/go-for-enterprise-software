// Instantiation: substituting type arguments for type parameters.
package main

import "fmt"

type Number interface{ ~int | ~float64 }

func Sum[T Number](xs ...T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

// Convert has two type parameters; callers usually give only the first.
func Convert[To, From Number](x From) To { return To(x) }

func main() {
	intSum := Sum[int] // explicit: a non-generic function value
	fmt.Printf("%T %v\n", intSum, intSum(2, 3))

	fmt.Println(Sum(1.5, 2))                 // inferred: untyped constants, float64
	fmt.Println(Convert[float64](7) / 2)     // partial: To given, From inferred (int)
	fmt.Println(Convert[int, float64](9.99)) // both given
}
