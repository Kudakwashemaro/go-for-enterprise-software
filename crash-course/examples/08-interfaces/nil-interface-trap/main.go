// The classic trap: an interface holding a nil pointer is not nil.
package main

import "fmt"

type MyErr struct{ Msg string }

func (e *MyErr) Error() string { return e.Msg }

// check returns a nil *MyErr when all is well. That is the bug.
func check(ok bool) error {
	var e *MyErr // nil pointer
	if !ok {
		e = &MyErr{"failed"}
	}
	return e // the error interface now holds (type *MyErr, value nil)
}

// checkFixed returns a literal nil interface when all is well.
func checkFixed(ok bool) error {
	if !ok {
		return &MyErr{"failed"}
	}
	return nil
}

func main() {
	err := check(true)
	fmt.Printf("check:      err == nil is %-5v (dynamic type %T)\n", err == nil, err)
	err = checkFixed(true)
	fmt.Printf("checkFixed: err == nil is %-5v (dynamic type %T)\n", err == nil, err)
}
