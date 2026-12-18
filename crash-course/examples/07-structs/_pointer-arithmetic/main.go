// EXPECT-COMPILE-ERROR: Go has no pointer arithmetic. To walk through
// memory, use a slice and an index instead.
package main

import "fmt"

func main() {
	nums := [3]int{10, 20, 30}
	p := &nums[0]
	p++
	fmt.Println(*(p + 1))
}
