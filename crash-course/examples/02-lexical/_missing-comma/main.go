// EXPECT-COMPILE-ERROR: a semicolon is inserted after the string "two".
package main

import "fmt"

func main() {
	fmt.Println(
		"one",
		"two"
	)
}
