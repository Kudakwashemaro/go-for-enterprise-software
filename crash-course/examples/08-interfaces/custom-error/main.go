// A custom error type carries details that the caller can inspect.
package main

import "fmt"

// ParseError implements error through its Error method.
type ParseError struct {
	Line int
	Msg  string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("line %d: %s", e.Line, e.Msg)
}

func parse(lines []string) error {
	for i, l := range lines {
		if l == "" {
			return &ParseError{Line: i + 1, Msg: "empty line"}
		}
	}
	return nil
}

func main() {
	err := parse([]string{"a", "b", "", "d"})
	fmt.Println(err) // fmt calls err.Error()

	// The static type is error; a type assertion recovers the details.
	if pe, ok := err.(*ParseError); ok {
		fmt.Println("bad line number:", pe.Line)
	}
}
