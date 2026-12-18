// Labels let break and continue refer to an outer loop.
package main

import "fmt"

func main() {
	grid := [][]int{{1, 2, 3}, {4, -5, 6}, {7, 8, 9}}

Search: // stop both loops at the first negative number
	for r, row := range grid {
		for c, v := range row {
			if v < 0 {
				fmt.Printf("found %d at row %d, column %d\n", v, r, c)
				break Search
			}
		}
	}

Rows: // skip the rest of a row containing a negative number
	for r, row := range grid {
		sum := 0
		for _, v := range row {
			if v < 0 {
				fmt.Println("row", r, "skipped")
				continue Rows
			}
			sum += v
		}
		fmt.Println("row", r, "sum", sum)
	}
}
