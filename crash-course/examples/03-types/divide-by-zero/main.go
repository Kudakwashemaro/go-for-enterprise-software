// Dividing an integer by a zero variable panics at run time.
package main

import "fmt"

func main() {
	total, count := 10, 0
	fmt.Println("dividing...")
	fmt.Println(total / count)
	fmt.Println("never printed")
}
