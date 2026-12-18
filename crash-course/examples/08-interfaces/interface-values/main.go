// An interface value holds a dynamic type and a dynamic value.
package main

import "fmt"

type Shape interface{ Area() float64 }

type Rect struct{ W, H float64 }

func (r Rect) Area() float64 { return r.W * r.H }

type Square struct{ Side float64 }

func (s *Square) Area() float64 { return s.Side * s.Side } // pointer receiver

func show(s Shape) {
	fmt.Printf("type %-13T value %-8s nil? %v\n", s, fmt.Sprint(s), s == nil)
}

func main() {
	var s Shape // nil: no dynamic type, no dynamic value
	show(s)
	r := Rect{3, 4}
	s = r // the interface holds a copy of r
	r.W = 100
	show(s)
	s = &Square{2} // a *Square: its method set has Area
	show(s)

	var x any = 42 // any = interface{}: every type implements it
	fmt.Printf("%T %v\n", x, x)
	x = "now a string"
	fmt.Printf("%T %v\n", x, x)
	x = []int{1, 2}
	fmt.Printf("%T %v\n", x, x)
}
