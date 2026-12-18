// EXPECT-COMPILE-ERROR: the bytes of a string cannot be changed.
package main

import "fmt"

func main() {
	s := "cat"
	s[0] = 'b'
	fmt.Println(s)
}
