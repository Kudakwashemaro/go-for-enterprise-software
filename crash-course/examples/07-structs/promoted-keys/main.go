// Go 1.27: a struct literal key may name a promoted field.
package main

import "fmt"

type Point struct{ X, Y int }

type Named struct {
	Point
	Name string
}

func main() {
	old := Named{Point: Point{X: 1, Y: 2}, Name: "a"} // before Go 1.27
	now := Named{X: 1, Y: 2, Name: "a"}               // since Go 1.27
	fmt.Println(old == now)
	fmt.Printf("%+v\n", now)
	fmt.Printf("%+v\n", Named{Y: 9}) // omitted fields are still zero
}
