// Constraints are interfaces; a union of ~T terms lists the allowed types.
package main

import "fmt"

// Number's type set: all types whose underlying type is int, int64 or float64.
type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](xs []T) T {
	var total T // the zero value of T
	for _, x := range xs {
		total += x // allowed: every type in Number's type set has +
	}
	return total
}

type Celsius float64 // underlying type float64, so it is in ~float64

func main() {
	fmt.Println(Sum([]int{1, 2, 3}))
	fmt.Println(Sum([]float64{1.5, 2.25}))
	fmt.Println(Sum([]Celsius{20.5, 21}))
}
