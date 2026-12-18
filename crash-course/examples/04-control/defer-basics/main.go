// Deferred calls run last-in, first-out when the function returns.
// Their arguments are evaluated when the defer statement runs.
package main

import "fmt"

func main() {
	fmt.Println("start")
	for i := range 3 {
		defer fmt.Println("deferred", i)
	}

	x := 1
	defer fmt.Println("argument evaluated at defer time:", x)
	x = 2
	defer func() { fmt.Println("closure reads x when it runs:", x) }()
	x = 3
	fmt.Println("end of main, x =", x)
}
