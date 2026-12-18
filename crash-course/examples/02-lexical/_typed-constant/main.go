// EXPECT-COMPILE-ERROR: a typed constant is not converted for you.
package main

import "fmt"

const limit int32 = 100 // typed: limit has type int32

func main() {
	var total int64 = limit
	fmt.Println(total)
}
