// The single-value form panics when the assertion is false.
package main

import "fmt"

func main() {
	var x any = "forty-two"
	n := x.(int)
	fmt.Println(n)
}
