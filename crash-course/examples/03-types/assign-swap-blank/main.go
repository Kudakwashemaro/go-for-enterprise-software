// Tuple assignment, the swap idiom and the blank identifier.
package main

import (
	"fmt"
	"strconv"
)

func main() {
	a, b := 1, 2
	a, b = b, a // all right-hand values are evaluated first, then assigned
	fmt.Println(a, b)

	x, y := 0, 1
	x, y = y, x+y // one Fibonacci step, no temporary variable
	fmt.Println(x, y)

	n, err := strconv.Atoi("12")
	m, err := strconv.Atoi("x") // legal: m is new, so err is only reassigned
	fmt.Println(n, m, err)

	// _ throws a value away. Println returns the byte count and an error.
	count, _ := fmt.Println("hello")
	_, err = strconv.Atoi("7")
	fmt.Println(count, err)
}
