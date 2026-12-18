// Widths, precision and flags line values up into columns.
package main

import "fmt"

func main() {
	fmt.Printf("|%5d|%-5d|%05d|\n", 42, 42, 42)
	fmt.Printf("|%8.2f|%-8.2f|%+.1f|\n", 3.14159, 3.14159, 3.14159)
	fmt.Printf("|%6s|%-6s|%.2s|\n", "Go", "Go", "Golang")

	// A small table: %-8s pads text on the right, %6d and %8.2f pad on the left.
	fmt.Printf("%-8s %6s %8s\n", "Subject", "Mark", "Average")
	fmt.Printf("%-8s %6d %8.2f\n", "Maths", 78, 71.5)
	fmt.Printf("%-8s %6d %8.2f\n", "Physics", 9, 64.25)

	// [n] picks the argument by position, so one value can be used twice.
	fmt.Printf("%[1]d is %[1]x in hex and %[1]b in binary\n", 10)
}
