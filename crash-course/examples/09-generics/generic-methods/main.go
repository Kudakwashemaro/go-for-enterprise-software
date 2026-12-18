// Go 1.27: a method may declare its own type parameters.
package main

import (
	"fmt"
	"strconv"
)

type List[E any] []E

// Map applies f to every element. E comes from the receiver; F is the
// method's own type parameter.
func (l List[E]) Map[F any](f func(E) F) List[F] {
	r := make(List[F], len(l))
	for i, x := range l {
		r[i] = f(x)
	}
	return r
}

func main() {
	nums := List[int]{1, 2, 3}
	strs := nums.Map(strconv.Itoa) // F inferred: string
	half := nums.Map[float64](func(n int) float64 { return float64(n) / 2 })
	fmt.Printf("%T %q\n", strs, strs)
	fmt.Printf("%T %v\n", half, half)

	// The result is a List too, so calls chain.
	squares := nums.Map(func(n int) int { return n * n }).Map(strconv.Itoa)
	fmt.Printf("%T %q\n", squares, squares)

	toBool := nums.Map[bool] // a method value needs F, given explicitly here
	fmt.Printf("%T\n", toBool)
}
