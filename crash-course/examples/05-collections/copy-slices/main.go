// copy copies min(len(dst), len(src)) elements and returns that count.
package main

import (
	"fmt"
	"slices"
)

func main() {
	src := []int{1, 2, 3, 4, 5}
	dst := make([]int, 3)
	n := copy(dst, src)
	fmt.Println(n, dst)

	n = copy(src, src[2:]) // overlapping is fine: shift left by two
	fmt.Println(n, src)

	b := make([]byte, 5)
	copy(b, "Hello, World") // special case: bytes from a string
	fmt.Println(string(b))

	// An independent copy, so changes do not leak back.
	orig := []int{1, 2, 3}
	clone := slices.Clone(orig) // or: append([]int(nil), orig...)
	clone[0] = 100
	fmt.Println(orig, clone)
}
