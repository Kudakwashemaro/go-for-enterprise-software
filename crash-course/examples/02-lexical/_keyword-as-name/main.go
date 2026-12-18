// EXPECT-COMPILE-ERROR: type is a keyword, so it cannot name a variable.
package main

import "fmt"

func main() {
	type := "admin"
	fmt.Println(type)
}
