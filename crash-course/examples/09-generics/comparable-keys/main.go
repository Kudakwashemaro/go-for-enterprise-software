// comparable: the constraint for map keys and ==.
package main

import "fmt"

// Count needs K as a map key, so K must be comparable (any would not do).
func Count[K comparable](xs []K) map[K]int {
	m := make(map[K]int)
	for _, x := range xs {
		m[x]++
	}
	return m
}

type Point struct{ X, Y int } // a struct of comparable fields is comparable

func main() {
	fmt.Println(Count([]string{"go", "java", "go"}))
	fmt.Println(Count([]Point{{1, 2}, {1, 2}, {0, 0}}))
}
