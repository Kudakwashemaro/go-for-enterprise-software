// A nil map reads like an empty map, but writing to it panics.
package main

import "fmt"

func main() {
	var m map[string]int // nil: declared but never made
	fmt.Println(len(m), m["x"], m == nil)
	m["x"] = 1 // run-time panic
	fmt.Println("never reached")
}
