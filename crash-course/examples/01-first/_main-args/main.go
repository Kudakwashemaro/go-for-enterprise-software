// EXPECT-COMPILE-ERROR: main must take no arguments and return nothing.
package main

import "fmt"

func main(args []string) {
	fmt.Println(args)
}
