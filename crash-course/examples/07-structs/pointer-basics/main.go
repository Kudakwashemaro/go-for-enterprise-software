// Pointers: & takes an address, * follows it.
package main

import "fmt"

// double gets a copy of the pointer, and the copy points to n too.
func double(p *int) { *p *= 2 }

func main() {
	n := 21
	p := &n // p has type *int and points to the variable n
	fmt.Println(n, *p)

	*p = 50 // writing through p changes n
	double(&n)
	fmt.Println(n, p == &n) // equal: both point to the same variable

	var none *int // the zero value of a pointer type is nil
	fmt.Println(none, none == nil)
}
