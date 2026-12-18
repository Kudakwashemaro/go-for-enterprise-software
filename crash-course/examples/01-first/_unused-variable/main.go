// EXPECT-COMPILE-ERROR: total is declared but never used.
package main

import "fmt"

func main() {
	count := 3
	total := 10
	fmt.Println(count)
}
