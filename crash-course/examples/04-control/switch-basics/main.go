// The first matching case runs, then control leaves the switch.
package main

import "fmt"

func size(n int) string {
	switch n {
	case 1, 2, 3: // several values in one case
		return "small"
	case 4, 5, 6:
		return "medium"
	default:
		return "large"
	}
}

func main() {
	fmt.Println(size(2), size(5), size(9))

	switch day := "Sat"; day { // init statement, then the expression
	case "Sat", "Sun":
		fmt.Println(day, "is weekend") // no break needed
	case "Fri":
		fmt.Println(day, "is nearly weekend")
	}
}
