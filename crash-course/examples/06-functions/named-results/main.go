// Named results start at their zero values and act as local variables.
package main

import (
	"fmt"
	"strings"
)

// The names document what each int means. A bare return returns them.
func minMax(nums []int) (lo, hi int) {
	if len(nums) == 0 {
		return // 0, 0
	}
	lo, hi = nums[0], nums[0]
	for _, n := range nums[1:] {
		lo = min(lo, n)
		hi = max(hi, n)
	}
	return
}

// Named results, but an explicit return: clearer in longer functions.
func splitPair(s string) (key, value string, ok bool) {
	key, value, ok = strings.Cut(s, "=")
	if !ok {
		return "", "", false
	}
	return strings.TrimSpace(key), strings.TrimSpace(value), true
}

func main() {
	fmt.Println(minMax([]int{4, -2, 9, 3}))
	fmt.Println(minMax(nil))
	k, v, ok := splitPair("port = 8080")
	fmt.Printf("%q %q %t\n", k, v, ok)
	k, v, ok = splitPair("no equals sign")
	fmt.Printf("%q %q %t\n", k, v, ok)
}
