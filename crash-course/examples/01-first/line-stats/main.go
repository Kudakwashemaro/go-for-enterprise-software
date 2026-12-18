// Read standard input line by line until it ends, counting lines and words.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	in := bufio.NewScanner(os.Stdin)
	lines, words := 0, 0

	for in.Scan() { // Scan returns false at end of input, or on an error
		line := in.Text()
		lines++
		words += len(strings.Fields(line)) // Fields splits on runs of spaces
		fmt.Printf("%2d: %q\n", lines, line)
	}
	if err := in.Err(); err != nil { // nil at a normal end of input
		fmt.Println("read error:", err)
		return
	}
	fmt.Println("lines:", lines, "words:", words)
}
