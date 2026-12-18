// A function of type func(yield func(V) bool) can be ranged over (Go 1.23).
package main

import (
	"fmt"
	"iter"
	"slices"
)

// countdown returns an iterator over from, from-1, ..., 0.
func countdown(from int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := from; i >= 0; i-- {
			if !yield(i) { // the loop body broke out
				fmt.Println("(stopped early)")
				return
			}
		}
	}
}

func main() {
	for n := range countdown(3) {
		fmt.Print(n, " ")
	}
	fmt.Println()

	for n := range countdown(10) {
		if n < 8 {
			break
		}
		fmt.Print(n, " ")
	}

	// The standard library returns iterators too.
	for i, w := range slices.Backward([]string{"a", "b", "c"}) {
		fmt.Printf("%d:%s ", i, w)
	}
	fmt.Println()
}
