// Following a nil pointer is a run-time panic, not undefined behaviour.
package main

import "fmt"

type Config struct {
	Name string
}

func main() {
	var c *Config // nil: it points to no Config
	fmt.Println("c is nil:", c == nil)
	fmt.Println(c.Name) // c.Name means (*c).Name, and *c panics
}
