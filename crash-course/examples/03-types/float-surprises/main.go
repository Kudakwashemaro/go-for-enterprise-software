// Floating-point values are binary approximations; compare with a tolerance.
package main

import (
	"fmt"
	"math"
)

func main() {
	a, b := 0.1, 0.2
	sum := a + b
	fmt.Println(sum, sum == 0.3)
	fmt.Printf("%.20f\n", a) // 0.1 has no exact binary form

	const epsilon = 1e-9
	fmt.Println(math.Abs(sum-0.3) < epsilon)

	var f32 float32 = 16_777_216 // 2^24: float32 has 24 bits of precision
	fmt.Println(f32+1 == f32)

	zero := 0.0
	fmt.Println(1/zero, -1/zero, zero/zero) // no panic for floats
	nan := math.NaN()
	fmt.Println(nan == nan, math.IsNaN(nan))
}
