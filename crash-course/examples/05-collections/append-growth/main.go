// append returns a slice that may point to a new, larger array.
package main

import "fmt"

func main() {
	var s []int // nil slice: len 0, cap 0
	lastCap := cap(s)
	for i := range 20 {
		s = append(s, i)
		if cap(s) != lastCap {
			fmt.Printf("len %2d: cap %2d -> %2d (new array)\n", len(s), lastCap, cap(s))
			lastCap = cap(s)
		}
	}

	t := append([]int{}, 1, 2, 3) // append several values
	t = append(t, s[:2]...)       // append another slice with ...
	b := append([]byte("go"), "pher"...)
	fmt.Println(t, string(b))
}
