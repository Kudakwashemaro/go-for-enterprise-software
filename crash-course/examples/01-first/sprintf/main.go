// Sprint, Sprintln and Sprintf return the text instead of printing it.
package main

import "fmt"

func main() {
	name, mark := "Kuda", 87

	label := fmt.Sprintf("%s scored %d%%", name, mark)
	fmt.Println(label)
	fmt.Println("length in bytes:", len(label))

	a := fmt.Sprint("x", 1, 2, "y")   // same spacing rule as Print
	b := fmt.Sprintln("x", 1, 2, "y") // same as Println, newline included
	fmt.Printf("%q\n%q\n", a, b)

	// Sprint is the easy way to turn any value into text.
	text := fmt.Sprint(3.5) + " and " + fmt.Sprint(true)
	fmt.Println(text)
}
