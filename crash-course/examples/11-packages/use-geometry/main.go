// A program that uses the geometry package from another directory.
package main

import (
	"fmt"

	"gocrash/examples/11-packages/geometry" // module path + directory
)

func main() {
	r := geometry.NewRect(3, 4.5, "door")
	fmt.Println(r.Label(), r.W, r.H, r.Area())

	big := geometry.Double(r)
	fmt.Println(big.Label(), big.W, big.H, big.Area())

	c := geometry.Circle{R: 1.5}
	fmt.Println(c.Area(), c.Bounds().W)

	fmt.Printf("%+v\n", r) // fmt can print unexported fields (by reflection)
}
