// new(T) and, since Go 1.26, new(expr).
package main

import "fmt"

type Point struct{ X, Y int }

// Options uses pointer fields to mean "optional": nil is "not set".
type Options struct {
	Retries *int
	Verbose *bool
}

func main() {
	a, b := new(int), new(Point) // zero values; new(Point) is like &Point{}
	c, d := new(42), new("hi")   // Go 1.26: an *int and a *string
	fmt.Println(*a, *b, *c, *d)

	opts := Options{Retries: new(3)} // no temporary variable needed
	fmt.Println(*opts.Retries, opts.Verbose == nil)

	fmt.Println(new(1) == new(1)) // two new variables, two addresses
}
