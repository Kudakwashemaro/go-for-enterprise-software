// Variables declared in an if's init statement belong to the if
// and its else branches only.
package main

import (
	"fmt"
	"strconv"
)

func classify(input string) {
	if n, err := strconv.Atoi(input); err != nil {
		fmt.Printf("%q is not a number: %v\n", input, err)
	} else if n < 0 {
		fmt.Printf("%q is negative\n", input)
	} else {
		fmt.Printf("%q doubled is %d\n", input, 2*n)
	}
}

func main() {
	classify("21")
	classify("-7")
	classify("abc")
}
