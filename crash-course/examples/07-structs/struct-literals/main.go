// Struct types, struct literals and the zero value.
package main

import "fmt"

type Point struct {
	X, Y int
}

func main() {
	a := Point{X: 3, Y: 4} // keyed: any order
	b := Point{Y: 4}       // omitted fields get their zero value
	c := Point{3, 4}       // positional: every field, in order
	var z Point            // the zero value: every field is zero
	fmt.Println(a, b, c, z)
	fmt.Printf("%+v %#v\n", a, a) // %+v adds field names, %#v is Go syntax

	d := a // assignment copies the whole struct
	d.X = 100
	fmt.Println("a:", a, "d:", d)
}
