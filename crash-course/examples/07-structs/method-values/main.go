// Method values bind a receiver; method expressions take it as an argument.
package main

import "fmt"

type Point struct{ X, Y int }

func (p Point) String() string { return fmt.Sprintf("(%d,%d)", p.X, p.Y) }

func (p *Point) Move(dx, dy int) { p.X += dx; p.Y += dy }

func main() {
	p := Point{1, 2}

	show := p.String // method value: a copy of p is saved now
	p.X = 100
	fmt.Println(show(), p.String())

	move := p.Move // like (&p).Move: the pointer is saved
	move(1, 1)
	move(1, 1)
	fmt.Println(p.String())

	str := Point.String // method expression: func(Point) string
	mv := (*Point).Move // method expression: func(*Point, int, int)
	mv(&p, -100, 0)
	fmt.Println(str(p))
}
