// Function declarations: parameters, results, and multiple results.
package main

import "fmt"

// Consecutive parameters of the same type can share it.
func add(a, b int) int {
	return a + b
}

// divmod returns two results.
func divmod(a, b int) (int, int) {
	return a / b, a % b
}

func greet(name string) { // no result
	fmt.Println("hello,", name)
}

func main() {
	fmt.Println(add(2, 3))

	q, r := divmod(17, 5)
	fmt.Println(q, r)

	_, r = divmod(9, 4) // the blank identifier discards a result
	fmt.Println(r)

	greet("Tariro")

	// A call with several results can be the whole argument list of another.
	fmt.Println(add(divmod(17, 5)))
}
