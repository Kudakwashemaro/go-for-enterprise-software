// A 2-D slice is a slice of slices; each row is made separately.
package main

import "fmt"

func main() {
	grid := make([][]int, 3)
	for r := range grid {
		grid[r] = make([]int, 4)
	}
	grid[1][2] = 5
	for _, row := range grid {
		fmt.Println(row)
	}

	// Rows may have different lengths: Pascal's triangle.
	tri := make([][]int, 5)
	for i := range tri {
		tri[i] = make([]int, i+1)
		tri[i][0], tri[i][i] = 1, 1
		for j := 1; j < i; j++ {
			tri[i][j] = tri[i-1][j-1] + tri[i-1][j]
		}
	}
	fmt.Println(tri)

	board := [][]string{{"x", "o"}, {"o", "x"}} // inner types elided
	fmt.Println(board, len(board), len(board[0]))
}
