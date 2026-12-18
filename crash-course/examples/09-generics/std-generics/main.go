// The slices and maps packages: generic functions you use every day.
package main

import (
	"fmt"
	"maps"
	"slices"
)

type Names []string

func main() {
	n := Names{"Tariro", "Ann", "Sam"}
	slices.Sort(n) // S = Names, E = string
	fmt.Println(n, slices.Index(n, "Sam"), slices.Contains(n, "Bob"))

	c := slices.Clone(n) // S ~[]E keeps the named type
	fmt.Printf("%T %v\n", c, c)

	ages := map[string]int{"Sam": 31, "Ann": 25, "Tariro": 20}
	keys := slices.Sorted(maps.Keys(ages)) // iter.Seq[string] -> []string
	fmt.Println(keys, slices.Max(slices.Collect(maps.Values(ages))))
}
