// EXPECT-COMPILE-ERROR: a key may not set a field inside an embedded
// struct that another key sets as a whole, and the path to the field
// may not go through an embedded pointer.
package main

import "fmt"

type Point struct{ X, Y int }

type Named struct {
	Point
	Name string
}

type PtrNamed struct {
	*Point
	Name string
}

func main() {
	a := Named{Point: Point{1, 2}, X: 5}
	b := PtrNamed{X: 1, Name: "b"}
	fmt.Println(a, b)
}
