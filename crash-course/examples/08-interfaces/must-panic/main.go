// Panic for programmer mistakes, not for expected failures.
package main

import (
	"fmt"
	"regexp"
)

// MustCompile panics on a bad pattern: the pattern is part of the program,
// so a bad one is a bug to fix, not a condition to handle at run time.
var datePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func main() {
	fmt.Println(datePattern.MatchString("2026-12-17"))
	bad := regexp.MustCompile(`([a-z]+`) // missing ")": a bug
	fmt.Println(bad)
}
