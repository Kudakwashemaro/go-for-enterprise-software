// Wrapping errors with %w, then finding them again with errors.Is and As.
package main

import (
	"errors"
	"fmt"
)

// ErrNotFound is a sentinel error: a fixed value callers compare against.
var ErrNotFound = errors.New("not found")

type ParseError struct{ Line int }

func (e *ParseError) Error() string { return fmt.Sprint("bad line ", e.Line) }

func findUser(id int) error {
	return fmt.Errorf("find user %d: %w", id, ErrNotFound) // %w wraps
}

func loadConfig() error {
	err := &ParseError{Line: 7}
	return fmt.Errorf("load config: %w", err)
}

func main() {
	err := fmt.Errorf("handle request: %w", findUser(42)) // two layers
	fmt.Println(err)
	fmt.Println("err == ErrNotFound:", err == ErrNotFound) // false: wrapped
	fmt.Println("errors.Is:", errors.Is(err, ErrNotFound)) // true: searches the chain
	fmt.Println("Unwrap once:", errors.Unwrap(err))        // one layer off

	err = loadConfig()
	var pe *ParseError
	if errors.As(err, &pe) { // finds a *ParseError in the chain, stores it in pe
		fmt.Println("errors.As: line", pe.Line)
	}
	if pe, ok := errors.AsType[*ParseError](err); ok { // Go 1.26, generic
		fmt.Println("errors.AsType: line", pe.Line)
	}
}
