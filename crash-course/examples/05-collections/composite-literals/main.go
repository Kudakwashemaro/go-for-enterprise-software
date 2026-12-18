// Inside a composite literal, inner literals may drop their type.
package main

import "fmt"

type Point struct{ X, Y int }

func main() {
	pts := []Point{{1, 2}, {3, 4}}                       // Point{1, 2}, ...
	ptrs := []*Point{{5, 6}}                             // &Point{5, 6}
	named := map[string]Point{"origin": {0, 0}}          // value type elided
	labels := map[Point]string{{1, 2}: "a"}              // key type elided
	matrix := [][]int{{1, 2}, {3, 4, 5}}                 // []int{1, 2}, ...
	filter := [10]float32{-1, 4: -0.1, -0.1, 9: -1}      // index keys
	vowels := [128]bool{'a': true, 'e': true, 'i': true} // rune keys
	fmt.Println(pts, *ptrs[0], named, labels, matrix)
	fmt.Println(filter, vowels['e'], vowels['z'])
}
