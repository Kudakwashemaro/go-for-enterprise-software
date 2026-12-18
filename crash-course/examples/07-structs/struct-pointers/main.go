// Pointers to structs: p.X is shorthand for (*p).X.
package main

import "fmt"

type Point struct{ X, Y int }

func moveCopy(p Point) { p.X += 10 } // changes its own copy only
func movePtr(p *Point) { p.X += 10 } // (*p).X += 10: changes the caller's

// newPoint returns the address of its local variable. That is safe:
// the compiler sees that pt outlives the call and keeps it alive.
func newPoint(x, y int) *Point {
	pt := Point{x, y}
	return &pt
}

func main() {
	pt := Point{1, 2}
	moveCopy(pt)
	movePtr(&pt)
	fmt.Println(pt)

	a, b := newPoint(5, 7), newPoint(5, 7)
	a.Y = 0
	fmt.Println(*a, *b, a == b) // two separate variables

	c := &Point{X: 1} // &T{...} makes a new variable and gives its address
	fmt.Printf("%v %+v\n", c, c)
}
