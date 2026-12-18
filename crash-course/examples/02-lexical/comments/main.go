// A comment directly above a declaration documents it; go doc shows it.
package main

import "fmt"

/* A general comment starts with slash-star, ends with star-slash
and may span several lines. */

// half returns n divided by two. Doc comments start with the name.
func half(n int) int {
	return n / 2
}

func main() {
	x := 10 /* no newline inside, so this acts like a space */ + 2
	fmt.Println(x, half(x)) // a line comment runs to the end of the line
	// fmt.Println("commented out, so it never runs")
	fmt.Println("// inside a string literal is not a comment")
}
