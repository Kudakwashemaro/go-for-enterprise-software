// cmp.Ordered: every type that supports < <= >= >.
package main

import (
	"cmp"
	"fmt"
)

// Largest returns the largest of its arguments; it needs at least one.
func Largest[T cmp.Ordered](first T, rest ...T) T {
	best := first
	for _, x := range rest {
		if x > best {
			best = x
		}
	}
	return best
}

type Grade string

func main() {
	fmt.Println(Largest(3, 9, 4))
	fmt.Println(Largest(2.5, -1))
	fmt.Println(Largest("pear", "apple", "fig"))
	fmt.Println(Largest[Grade]("B", "A", "C")) // ~string covers Grade
	fmt.Println(cmp.Compare(2, 5), cmp.Compare("b", "a"), cmp.Less(1.0, 2.0))
}
