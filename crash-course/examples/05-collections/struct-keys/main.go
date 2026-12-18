// Any comparable type can be a map key, including structs and arrays.
// (Structs are covered in Section 7; here a struct just groups two ints.)
package main

import "fmt"

type Point struct{ X, Y int }

func main() {
	visits := map[Point]int{}
	path := []Point{{0, 0}, {1, 0}, {0, 0}, {1, 1}, {0, 0}}
	for _, p := range path {
		visits[p]++
	}
	fmt.Println(visits[Point{0, 0}], visits[Point{5, 5}])
	fmt.Println(visits)

	// To change a struct stored in a map, read it, change it, store it.
	where := map[string]Point{"home": {1, 2}}
	p := where["home"]
	p.X = 10
	where["home"] = p
	fmt.Println(where)
}
