// A generic function: type parameters go in square brackets.
package main

import "fmt"

// Index returns the position of x in s, or -1. T is a type parameter;
// its constraint, comparable, is what allows v == x.
func Index[T comparable](s []T, x T) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return -1
}

// Reverse needs no operation on T at all, so any is enough.
func Reverse[T any](s []T) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func main() {
	fmt.Println(Index([]int{10, 20, 30}, 20))             // T inferred: int
	fmt.Println(Index([]string{"a", "b"}, "z"))           // T inferred: string
	fmt.Println(Index[float64]([]float64{1.5, 2.5}, 2.5)) // T given explicitly

	words := []string{"one", "two", "three"}
	Reverse(words)
	fmt.Println(words)
}
