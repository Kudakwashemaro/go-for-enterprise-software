// EXPECT-COMPILE-ERROR: constants have no size limit, but typed values must fit their type.
package main

import "fmt"

const Huge = 1 << 100 // fine: an untyped constant can be this big

func main() {
	fmt.Println(Huge)        // here Huge must become an int: it overflows
	fmt.Println(int64(Huge)) // an explicit conversion cannot make it fit either
	const small int8 = 1000 / 4
	fmt.Println(small)
}
