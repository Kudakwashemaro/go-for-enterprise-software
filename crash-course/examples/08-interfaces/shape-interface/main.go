// An interface type lists methods; any type with those methods implements it.
package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rect struct{ W, H float64 }

func (r Rect) Area() float64      { return r.W * r.H }
func (r Rect) Perimeter() float64 { return 2 * (r.W + r.H) }

type Circle struct{ R float64 }

func (c Circle) Area() float64      { return math.Pi * c.R * c.R }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.R }

// Compile-time checks: the build fails here if a type stops implementing Shape.
var (
	_ Shape = Rect{}
	_ Shape = Circle{}
)

// describe works for every Shape, including types written later.
func describe(s Shape) string {
	return fmt.Sprintf("%T area %.2f perimeter %.2f", s, s.Area(), s.Perimeter())
}

func main() {
	shapes := []Shape{Rect{3, 4}, Circle{1}, Rect{W: 2, H: 2}}
	for _, s := range shapes {
		fmt.Println(describe(s))
	}
}
