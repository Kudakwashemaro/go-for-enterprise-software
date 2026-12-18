// error is an interface; a function reports failure by returning one.
package main

import (
	"errors"
	"fmt"
	"strconv"
)

// parseAge returns the age, or a non-nil error explaining what went wrong.
func parseAge(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse age %q: %v", s, err)
	}
	if n < 0 || n > 150 {
		return 0, errors.New("age out of range")
	}
	return n, nil
}

func main() {
	for _, in := range []string{"42", "abc", "-7"} {
		age, err := parseAge(in)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Println("age:", age)
	}
}
