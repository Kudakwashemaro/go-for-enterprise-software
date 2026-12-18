// A map of slices groups values by key. A missing key gives a nil
// slice, and append works on nil, so no special case is needed.
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	words := []string{"apple", "banana", "avocado", "cherry", "blueberry"}
	byLetter := make(map[byte][]string)
	for _, w := range words {
		first := w[0]
		byLetter[first] = append(byLetter[first], w)
	}
	for _, k := range slices.Sorted(maps.Keys(byLetter)) {
		fmt.Printf("%c: %v\n", k, byLetter[k])
	}
}
