// EXPECT-COMPILE-ERROR: Go never converts between types for you.
package main

import "fmt"

type Celsius float64
type Fahrenheit float64

func main() {
	count := 3
	price := 1.5
	fmt.Println(price * count) // float64 times int

	var total int64 = count // int and int64 are different types
	fmt.Println(total)

	var c Celsius = 20
	var f Fahrenheit = 68
	fmt.Println(c + f) // same underlying type, but different types
}
