// Methods: functions with a receiver, declared outside the type.
package main

import (
	"fmt"
	"math"
)

type Point struct{ X, Y float64 }

// Dist has a value receiver: p is a copy of the Point it is called on.
func (p Point) Dist(q Point) float64 { return math.Hypot(q.X-p.X, q.Y-p.Y) }

// Scale has a pointer receiver: it changes the Point it is called on.
func (p *Point) Scale(f float64) { p.X *= f; p.Y *= f }

// Any defined type of this package can have methods, not only structs.
type Celsius float64

func (c Celsius) Fahrenheit() float64 { return float64(c)*9/5 + 32 }

func main() {
	a, b := Point{0, 0}, Point{3, 4}
	fmt.Println(a.Dist(b))
	b.Scale(2) // b is addressable, so this means (&b).Scale(2)
	fmt.Println(b, a.Dist(b))
	fmt.Println(Celsius(37).Fahrenheit())
}
