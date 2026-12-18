// EXPECT-COMPILE-ERROR: strings are immutable, so a byte cannot be assigned.
package main

import "fmt"

func main() {
	s := "hello"
	s[0] = 'H'
	fmt.Println(s)
}
