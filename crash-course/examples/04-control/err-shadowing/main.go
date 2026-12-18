// The classic shadowing bug: := inside a block declares NEW variables.
package main

import (
	"fmt"
	"strconv"
)

func parsePortBuggy(s string) (int, error) {
	port := 8080 // default
	var err error
	if s != "" {
		port, err := strconv.Atoi(s) // BUG: new port and err, local to the if
		fmt.Println("  inside the if:", port, err)
	}
	return port, err // the outer variables: still 8080 and nil
}

func parsePortFixed(s string) (int, error) {
	port := 8080
	var err error
	if s != "" {
		port, err = strconv.Atoi(s) // = assigns to the outer variables
	}
	return port, err
}

func main() {
	p, err := parsePortBuggy("80x")
	fmt.Println("buggy returned:", p, err)

	// Same block: q is new, so := is allowed, and err is only assigned.
	q, err := parsePortFixed("80x")
	fmt.Println("fixed returned:", q, err)
}
