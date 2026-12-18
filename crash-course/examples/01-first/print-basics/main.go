// Print, Println and Printf: the three ways to write to standard output.
package main

import "fmt"

func main() {
	name := "Tariro"
	age := 20

	fmt.Print("Print does not end the line. ")
	fmt.Print("So this text continues it.\n")

	// Println puts a space between every operand and a newline at the end.
	fmt.Println("Name:", name, "Age:", age)

	// Print adds a space only between two operands that are both non-strings.
	fmt.Print("a", "b", 1, 2, "c", 3, "\n")

	// Printf fills each % verb with the next argument, in order.
	fmt.Printf("%s is %d years old.\n", name, age)
	fmt.Printf("Next year %s will be %d.\n", name, age+1)
}
