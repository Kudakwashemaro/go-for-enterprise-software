// What kind of constant an expression of untyped constants produces.
package main

import "fmt"

const (
	a         = 2 + 3.0       // integer and floating-point: floating-point 5
	b         = 15 / 4        // both integers: integer division, 3
	c         = 15 / 4.0      // a floating-point operand: 3.75
	d         = 'w' + 1       // rune and integer: the rune 'x'
	e         = "go" + "pher" // string
	f         = 3 < 4         // a comparison: untyped boolean
	g         = len("héllo")  // len of a constant string is a constant: 6 bytes
	h float64 = 3 / 2         // 3/2 is integer division first, then typed: 1
)

func main() {
	fmt.Printf("a=%v b=%v c=%v d=%q e=%v f=%v g=%v h=%v\n", a, b, c, d, e, f, g, h)
	fmt.Printf("%T %T %T %T %T %T %T %T\n", a, b, c, d, e, f, g, h)
}
