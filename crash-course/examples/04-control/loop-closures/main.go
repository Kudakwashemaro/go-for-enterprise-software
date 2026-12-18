// Since Go 1.22 each iteration of a for loop has its own loop variable,
// so closures created in the loop capture different variables.
package main

import "fmt"

func main() {
	var prints []func()
	for i := 0; i < 3; i++ {
		prints = append(prints, func() { fmt.Print(i, " ") })
	}
	for _, p := range prints {
		p()
	}
	fmt.Println()

	// The spec's own example: the next iteration's i starts as a copy of
	// this iteration's i, taken just before the post statement runs.
	prints = nil
	for i := 0; i < 5; i++ {
		prints = append(prints, func() { fmt.Print(i, " ") })
		i++
	}
	for _, p := range prints {
		p()
	}
	fmt.Println()
}
