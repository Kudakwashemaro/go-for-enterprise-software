// EXPECT-COMPILE-ERROR: := must declare at least one new variable.
package main

import "fmt"

func main() {
	total := 10
	total := 20 // use = to assign to an existing variable
	fmt.Println(total)
}
