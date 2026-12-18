// A final parameter ...T accepts zero or more T values as a []T.
package main

import "fmt"

func sum(label string, nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	fmt.Printf("%-5s len=%d nil=%t total=%d\n", label, len(nums), nums == nil, total)
	return total
}

func zeroFirst(nums ...int) {
	if len(nums) > 0 {
		nums[0] = 0
	}
}

func main() {
	sum("none")
	sum("three", 1, 2, 3)

	s := []int{4, 5, 6}
	sum("slice", s...) // pass an existing slice with ...

	zeroFirst(s...) // the slice is passed unchanged: same backing array
	fmt.Println(s)
}
