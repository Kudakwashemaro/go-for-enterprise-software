// EXPECT-VET-WARNING: string(n) gives the character with code n, not its digits.
package main

import "fmt"

func main() {
	n := 65
	fmt.Println("n as text: " + string(n))
}
