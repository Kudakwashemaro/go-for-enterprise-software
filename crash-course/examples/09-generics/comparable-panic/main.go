// any satisfies comparable, so == on a type parameter can panic at run time.
package main

import "fmt"

func Equal[T comparable](a, b T) bool { return a == b }

func main() {
	fmt.Println(Equal(1, 1))
	fmt.Println(Equal[any]("x", "x"))           // T = any: fine for strings
	fmt.Println(Equal[any]([]int{1}, []int{1})) // dynamic type []int: panic
}
