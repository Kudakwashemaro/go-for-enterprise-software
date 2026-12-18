// Map iteration order is not specified, so sort the keys when order matters.
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	ages := map[string]int{"Tariro": 20, "Kuda": 23, "Rufaro": 19, "Anesu": 21}

	for _, name := range slices.Sorted(maps.Keys(ages)) {
		fmt.Println(name, ages[name])
	}

	// When order does not matter (a sum, a count), range directly.
	total := 0
	for _, age := range ages {
		total += age
	}
	fmt.Println("total:", total)
}
