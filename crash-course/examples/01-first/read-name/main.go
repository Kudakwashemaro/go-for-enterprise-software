// Read a line of text, then a number, from standard input.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	in := bufio.NewScanner(os.Stdin) // reads standard input one line at a time

	fmt.Print("Your name: ")
	in.Scan()         // read the next line
	name := in.Text() // the line, without its newline

	fmt.Print("Your age: ")
	in.Scan()
	age, err := strconv.Atoi(in.Text()) // text to int; err is nil if it worked
	if err != nil {
		fmt.Println("\nThat is not a whole number:", err)
		return
	}
	fmt.Printf("\nHello, %s. Next year you will be %d.\n", name, age+1)
}
