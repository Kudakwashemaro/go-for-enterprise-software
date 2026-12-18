// A switch with no expression switches on true.
package main

import "fmt"

func grade(mark int) string {
	switch {
	case mark >= 75:
		return "A"
	case mark >= 65:
		return "B"
	case mark >= 50:
		return "C"
	default:
		return "F"
	}
}

func main() {
	for _, m := range []int{82, 67, 50, 31} {
		fmt.Print(m, ":", grade(m), " ")
	}
	fmt.Println()

	short := 4 // case expressions need not be constants
	for _, word := range []string{"", "Go", "language"} {
		switch n := len(word); { // init statement, no expression
		case n == 0:
			fmt.Println("empty")
		case n <= short:
			fmt.Println(word, "is short")
		default:
			fmt.Println(word, "is long")
		}
	}
}
