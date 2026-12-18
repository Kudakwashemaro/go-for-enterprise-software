// Identifiers: a letter, then letters and digits. Predeclared names are not reserved.
package main

import "fmt"

func main() {
	a, _x9, ThisVariableIsExported, αβ := 1, 2, 3, 4 // the spec's examples
	fmt.Println(a, _x9, ThisVariableIsExported, αβ)

	// len is predeclared, not a keyword, so an inner scope may reuse the name.
	// From here to the end of main, len is a string and len(x) no longer works.
	len := "I hid the built-in len"
	fmt.Println(len)
}
