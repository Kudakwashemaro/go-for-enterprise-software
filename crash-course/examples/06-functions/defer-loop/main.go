// Defers belong to the function, not to the loop body: in a loop they
// pile up until the function returns.
package main

import "fmt"

func main() {
	for i := range 3 {
		defer fmt.Println("deferred in loop:", i) // all run at the end of main
	}

	// Wrap the body in a function so that each iteration's defer
	// runs at the end of that iteration.
	for i := range 3 {
		func() {
			defer fmt.Println("  cleanup", i)
			fmt.Println("  work", i)
		}()
	}
	fmt.Println("end of main")
}
