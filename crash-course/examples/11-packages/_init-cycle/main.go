// EXPECT-COMPILE-ERROR: x needs y and y needs x, so neither can go first.
package main

import "fmt"

var x = y + 1

var y = double(x)

func double(n int) int { return 2 * n }

func main() {
	fmt.Println(x, y)
}
