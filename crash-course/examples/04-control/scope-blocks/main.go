// Each block can declare its own x; an inner x shadows an outer one.
package main

import "fmt"

var x = "package x" // package block

func show() {
	fmt.Println("show sees:", x) // main's x is not visible here
}

func main() {
	fmt.Println("1:", x)
	x := "main's x" // function block: shadows the package-level x
	fmt.Println("2:", x)
	{
		x := "inner x" // an explicit block
		fmt.Println("3:", x)
	}
	fmt.Println("4:", x)

	if x := 10; x > 5 { // the if statement's implicit block
		fmt.Println("5: if x =", x)
	}
	for x := range 1 { // the for statement's implicit block
		fmt.Println("6: for x =", x)
	}
	fmt.Println("7:", x)
	show()

	len := "len is just a name" // shadows the predeclared len
	fmt.Println("8:", len)
}
