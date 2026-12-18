// The built-ins not taught elsewhere: complex, real, imag, print, println.
package main

import (
	"fmt"
	"math/cmplx"
)

func main() {
	z := complex(3, 4) // complex128, from two float64 parts
	fmt.Println(z, real(z), imag(z), cmplx.Abs(z))
	fmt.Println(z*z, z == 3+4i)

	const c = complex(1, 0) // constant arguments give an untyped constant
	var n int = c           // 1 + 0i is representable as an int
	fmt.Println(n)

	// print and println write to standard error, for bootstrapping and debugging.
	println("println:", n, 2.5, true)
}
