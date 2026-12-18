// Breaking long lines where the automatic semicolons do no harm.
package main

import "fmt"

func main() {
	total := 1 +
		2 + // the line ends with "+", so no semicolon is inserted here
		3
	fmt.Println("total:", total)

	fmt.Println(
		"one",
		"two", // the trailing comma ends the line, not the string
	)

	// A semicolon may be omitted before a closing ")" or "}".
	double := func(n int) int { return n * 2 }
	fmt.Println(double(21))
}
