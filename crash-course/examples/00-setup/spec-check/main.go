// Reading the spec in practice: the grammar says the init statement and the
// post statement of a for clause are optional, and so is the condition.
package main

import "fmt"

func main() {
	// ForClause with all three parts.
	for i := 0; i < 3; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println("<- full ForClause")

	// Only a Condition: Go's "while" loop.
	n := 1
	for n < 100 {
		n *= 3
	}
	fmt.Println(n, "<- Condition only")

	// No Condition at all: an endless loop, left with break.
	count := 0
	for {
		count++
		if count == 4 {
			break
		}
	}
	fmt.Println(count, "<- no Condition, break")

	// RangeClause over an integer (since Go 1.22).
	for i := range 3 {
		fmt.Print(i, " ")
	}
	fmt.Println("<- RangeClause")
}
