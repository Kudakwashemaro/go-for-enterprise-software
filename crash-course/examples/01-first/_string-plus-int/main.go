// EXPECT-COMPILE-ERROR: + does not turn a number into text, as it does in Java.
package main

import "fmt"

func main() {
	age := 20
	fmt.Println("Age: " + age)
}
