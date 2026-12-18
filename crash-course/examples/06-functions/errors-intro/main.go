// Errors are values: return one as the last result and check it.
package main

import (
	"errors"
	"fmt"
	"strconv"
)

func parseAge(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parseAge %q: %w", s, err) // wrap with context
	}
	if n < 0 || n > 150 {
		return 0, errors.New("age out of range")
	}
	return n, nil // nil means "no error"
}

func main() {
	for _, input := range []string{"42", "abc", "200"} {
		age, err := parseAge(input)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Println("age:", age)
	}
}
