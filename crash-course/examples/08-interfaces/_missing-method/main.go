// EXPECT-COMPILE-ERROR: Tri has Area but no Perimeter, so it does not
// implement Shape. The compile-time assertion reports it at once.
package main

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Tri struct{ B, H float64 }

func (t *Tri) Area() float64 { return t.B * t.H / 2 }

var _ Shape = (*Tri)(nil)

func main() {}
