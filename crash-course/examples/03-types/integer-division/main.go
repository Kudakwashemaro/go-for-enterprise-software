// Integer division truncates toward zero; % takes the sign of the dividend.
package main

import "fmt"

func show(x, y int) {
	fmt.Printf("%3d / %2d = %2d    %3d %% %2d = %2d\n", x, y, x/y, x, y, x%y)
}

func main() {
	show(5, 3)
	show(-5, 3)
	show(5, -3)
	show(-5, -3)

	fmt.Println(7/2, 7.0/2, 7/2.0) // one floating-point operand: float division
	a, b := 7, 2
	fmt.Println(float64(a) / float64(b)) // variables need explicit conversions
}
