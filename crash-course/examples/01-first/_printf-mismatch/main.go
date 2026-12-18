// EXPECT-VET-WARNING: the verbs do not match the arguments, so go vet complains.
// The program still compiles and runs; fmt prints a %!marker where it went wrong.
package main

import "fmt"

func main() {
	age := 20
	fmt.Printf("Age: %s\n", age)
	fmt.Printf("Name: %s, age: %d\n", "Tariro")
}
