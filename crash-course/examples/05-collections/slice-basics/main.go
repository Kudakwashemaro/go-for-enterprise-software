// A slice describes part of an underlying array: pointer, length, capacity.
package main

import "fmt"

func main() {
	arr := [6]int{10, 20, 30, 40, 50, 60}
	s := arr[1:4] // elements 1, 2, 3 of arr
	fmt.Println(s, "len", len(s), "cap", cap(s))

	s = s[:cap(s)] // a slice can be resliced up to its capacity
	fmt.Println(s, "len", len(s), "cap", cap(s))

	fmt.Println(arr[:2], arr[4:], arr[:]) // missing indices default to 0 and len

	// make allocates a hidden array of zero values.
	m := make([]int, 3)     // len 3, cap 3
	r := make([]int, 0, 10) // len 0, cap 10: room to append
	fmt.Println(m, len(m), cap(m), r, len(r), cap(r))

	lit := []string{"a", "b", "c"} // a slice literal also makes a hidden array
	fmt.Println(lit, len(lit), cap(lit))
}
