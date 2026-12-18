// The slices and maps packages (generic, Go 1.21+) cover everyday jobs.
package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

func main() {
	nums := []int{5, 2, 8, 1, 9}
	slices.Sort(nums)
	fmt.Println(nums, slices.Index(nums, 8), slices.Index(nums, 7))
	fmt.Println(slices.Contains(nums, 9), slices.Max(nums))
	slices.Reverse(nums)
	fmt.Println(nums, slices.Equal(nums, []int{9, 8, 5, 2, 1}))

	words := []string{"pear", "fig", "banana", "kiwi"}
	slices.SortFunc(words, func(a, b string) int { // shortest first,
		return cmp.Or(cmp.Compare(len(a), len(b)), cmp.Compare(a, b)) // then A-Z
	})
	fmt.Println(words)

	stock := map[string]int{"pens": 12, "ink": 3, "paper": 40}
	fmt.Println(slices.Sorted(maps.Keys(stock))) // keys, sorted
	vals := slices.Collect(maps.Values(stock))   // values, in map order
	slices.Sort(vals)
	fmt.Println(vals)
	backup := maps.Clone(stock)
	backup["ink"] = 0
	fmt.Println(maps.Equal(stock, backup), stock["ink"])
}
