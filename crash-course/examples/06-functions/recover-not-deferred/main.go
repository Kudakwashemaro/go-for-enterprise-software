// recover only stops a panic when a deferred function calls it
// directly. Called anywhere else, it returns nil and does nothing.
package main

import "fmt"

func tryRecover() {
	if r := recover(); r != nil {
		fmt.Println("recovered:", r)
	}
}

func main() {
	fmt.Println("not panicking, recover returns", recover())

	defer func() {
		tryRecover() // called BY the deferred function: too deep, returns nil
	}()
	panic("boom")
}
