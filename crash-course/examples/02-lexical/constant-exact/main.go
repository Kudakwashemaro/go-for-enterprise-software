// Constant arithmetic is exact and has no size limit; only typed results must fit.
package main

import "fmt"

const Huge = 1 << 100        // 1267650600228229401496703205376: no integer type holds it
const Four int8 = Huge >> 98 // but this result fits in an int8

func main() {
	fmt.Println(Four)
	fmt.Println(Huge / (1 << 90)) // a constant expression whose result is 1024
	fmt.Println(float64(Huge))    // representable as a float64, so it converts

	// Floating-point constants are exact too, so this is true at compile time.
	fmt.Println(0.1+0.2 == 0.3)
	const third = 1.0 / 3
	fmt.Println(third*3 == 1)
}
