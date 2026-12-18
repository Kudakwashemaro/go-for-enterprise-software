// Package-level variables are initialized in dependency order, not source
// order. Then the init functions run, in source order. Then main.
package main

import "fmt"

var (
	a = trace("a", c+b) // needs b and c, so it goes last
	b = trace("b", f())
	c = trace("c", f())
	d = trace("d", 3) // f uses d, so d goes first
)

func f() int {
	d++
	return d
}

func trace(name string, v int) int {
	fmt.Printf("initialize %s = %d\n", name, v)
	return v
}

func init() { fmt.Println("first init function") }

func init() { fmt.Println("second init function") }

func main() {
	fmt.Println("main: a b c d =", a, b, c, d)
}
