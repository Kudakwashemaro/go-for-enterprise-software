// Floating-point and imaginary literals, and the complex numbers they build.
package main

import "fmt"

func main() {
	fmt.Println(72.40, 072.40, .25, 1., 1_5.)  // decimal point forms
	fmt.Println(1e6, 6.67428e-11, 1e3 == 1000) // exponent forms
	fmt.Println(0x1p-2, 0x2.p10, 0x1.Fp+0)     // hex mantissa, power-of-2 exponent

	c := 3 + 4i // an integer plus an imaginary literal: a complex128
	fmt.Println(c, real(c), imag(c), c*c)
	fmt.Printf("%T\n", c)
}
