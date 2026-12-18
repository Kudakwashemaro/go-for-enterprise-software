// Embedding interfaces: the new interface has the methods of both.
package main

import "fmt"

type Shape interface{ Area() float64 }

type Namer interface{ Name() string }

// NamedShape's method set is {Area, Name}.
type NamedShape interface {
	Shape
	Namer
}

type Room struct {
	Label string
	W, H  float64
}

func (r Room) Area() float64 { return r.W * r.H }
func (r Room) Name() string  { return r.Label }

func main() {
	var ns NamedShape = Room{"kitchen", 3, 4}
	fmt.Println(ns.Name(), ns.Area())

	// NamedShape's type set is a subset of Shape's, so it implements Shape:
	// the assignment needs no conversion.
	var s Shape = ns
	fmt.Println(s.Area())
}
