// Comparison operators give an untyped boolean.
package main

import "fmt"

type MyBool bool

func main() {
	x, y := 3, 5
	fmt.Println(x == y, x != y, x < y, x >= y)

	// Strings compare byte by byte, so upper case sorts before lower case.
	fmt.Println("apple" < "banana", "Zebra" < "apple", "go" < "golang")
	fmt.Println("é" > "z") // é starts with byte 0xC3, z is 0x7A

	var ok MyBool = x < y // an untyped bool can become a MyBool
	fmt.Printf("%v %T\n", ok, ok)
}
