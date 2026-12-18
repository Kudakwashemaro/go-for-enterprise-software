// An untyped constant takes whatever type the context needs.
package main

import "fmt"

const n = 10 // untyped integer constant

func main() {
	var f float64 = n // n becomes a float64
	var b byte = n    // n becomes a byte
	i := n            // no type asked for: the default type, int
	fmt.Println(f, b, i)
	fmt.Printf("%T %T %T\n", f, b, i)

	// The default type of each kind of untyped constant:
	fmt.Printf("%T %T %T %T %T %T\n", true, 'x', 42, 4.2, 4.2i, "hi")

	// An untyped floating-point constant may still hold a whole number.
	const whole = 5.0
	var k int = whole // allowed: 5.0 is representable as an int
	fmt.Println(k)
}
