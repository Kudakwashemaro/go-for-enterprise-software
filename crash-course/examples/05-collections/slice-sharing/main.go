// Slices of the same array share elements, which leads to surprises.
package main

import "fmt"

func main() {
	scores := []int{70, 80, 90, 60}
	middle := scores[1:3] // shares scores' backing array
	middle[0] = 99
	fmt.Println(scores, middle)

	// append writes into spare capacity when there is some, and the
	// spare capacity of firstTwo is the rest of names.
	names := []string{"ann", "ben", "cat", "dan"}
	firstTwo := names[:2] // len 2, cap 4
	firstTwo = append(firstTwo, "XXX")
	fmt.Println(names, firstTwo)

	// A full slice expression a[low:high:max] limits the capacity,
	// so append must copy to a new array and names stays intact.
	names = []string{"ann", "ben", "cat", "dan"}
	safe := names[0:2:2] // len 2, cap 2
	safe = append(safe, "XXX")
	fmt.Println(names, safe, cap(safe) >= 3)
}
