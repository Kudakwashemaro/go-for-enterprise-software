// Structs are comparable with == when all their fields are comparable.
package main

import "fmt"

type Point struct{ X, Y int }

func main() {
	p, q := Point{1, 2}, Point{X: 1, Y: 2}
	fmt.Println(p == q, p == Point{1, 3}) // compares the contents

	visits := map[Point]int{} // a comparable struct can be a map key
	visits[p]++
	visits[q]++
	fmt.Println(visits)
}
