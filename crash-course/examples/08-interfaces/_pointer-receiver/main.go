// EXPECT-COMPILE-ERROR: Area has a pointer receiver, so it is in the
// method set of *Square but not of Square: Square does not implement Shape.
package main

import "fmt"

type Shape interface{ Area() float64 }

type Square struct{ Side float64 }

func (s *Square) Area() float64 { return s.Side * s.Side }

func main() {
	var a Shape = &Square{2} // fine: *Square implements Shape
	var b Shape = Square{2}
	fmt.Println(a, b)
}
