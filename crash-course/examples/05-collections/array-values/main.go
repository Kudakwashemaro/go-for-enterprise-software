// Arrays are values: assigning or passing one copies every element.
package main

import "fmt"

func double(a [3]int) { // a is a copy of the caller's array
	for i := range a {
		a[i] *= 2
	}
}

func main() {
	a := [3]int{1, 2, 3}
	b := a // copies all three elements
	b[0] = 100
	fmt.Println(a, b)

	double(a)
	fmt.Println(a) // unchanged

	// Arrays of comparable elements compare element by element.
	fmt.Println(a == [3]int{1, 2, 3}, a == b)

	days := [...]string{"Mon", "Tue", "Wed"} // ... counts the elements
	sparse := [5]int{1: 10, 3: 30}           // keys are indices
	var grid [2][3]int                       // zero value: all zeros
	grid[1][2] = 7
	fmt.Println(len(days), days, sparse, grid)
	fmt.Printf("%T %T %T\n", a, days, grid) // the length is part of the type
}
