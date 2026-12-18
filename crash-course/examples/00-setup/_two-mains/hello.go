// EXPECT-COMPILE-ERROR: two files in one directory form one package,
// so two func main declarations collide.
package main

import "fmt"

func main() {
	fmt.Println("hello")
}
