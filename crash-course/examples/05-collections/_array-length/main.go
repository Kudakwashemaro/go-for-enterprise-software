// EXPECT-COMPILE-ERROR: [3]int and [4]int are different types,
// so one cannot be assigned to the other.
package main

import "fmt"

func main() {
	var three [3]int
	four := [4]int{1, 2, 3, 4}
	three = four
	fmt.Println(three)
}
