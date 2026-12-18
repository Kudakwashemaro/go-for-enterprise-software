// EXPECT-COMPILE-ERROR: n is declared by the if statement's init statement,
// so its scope ends where the if statement ends.
package main

import (
	"fmt"
	"strconv"
)

func main() {
	if n, err := strconv.Atoi("12"); err == nil {
		fmt.Println("parsed", n)
	}
	fmt.Println(n)
}
