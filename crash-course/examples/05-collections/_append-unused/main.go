// EXPECT-COMPILE-ERROR: append returns the new slice; it does not
// change s, so ignoring the result is an error.
package main

import "fmt"

func main() {
	s := []int{1, 2, 3}
	append(s, 4)
	fmt.Println(s)
}
