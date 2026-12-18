// EXPECT-COMPILE-ERROR: a semicolon is inserted after "main()", so the brace is cut off.
package main

import "fmt"

func main()
{
	fmt.Println("this never compiles")
}
