// EXPECT-COMPILE-ERROR: a label that no break, continue or goto uses
// is an error, like an unused variable.
package main

import "fmt"

func main() {
Outer:
	for i := range 3 {
		fmt.Println(i)
	}
}
