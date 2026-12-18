// Embedding is not inheritance: a promoted method never calls back
// into the outer type.
package main

import "fmt"

type Base struct{}

func (Base) Name() string { return "Base" }

// Hello calls b.Name(), and b is a Base, always.
func (b Base) Hello() string { return "Hello from " + b.Name() }

type Derived struct{ Base }

// Derived's Name shadows Base's Name for selectors on a Derived...
func (Derived) Name() string { return "Derived" }

func main() {
	var d Derived
	fmt.Println(d.Name())  // Derived: depth 0 wins
	fmt.Println(d.Hello()) // ...but Hello still calls Base.Name
}
