// Functions are values: store them, pass them, return them.
package main

import "fmt"

type binOp func(int, int) int // a named function type

func apply(op binOp, a, b int) int {
	return op(a, b)
}

func mul(a, b int) int { return a * b }

func main() {
	var f func(int, int) int // zero value: nil
	fmt.Println(f == nil)
	f = mul
	fmt.Println(f(6, 7), apply(mul, 3, 4))
	fmt.Printf("%T\n", f)

	ops := map[string]binOp{
		"+": func(a, b int) int { return a + b }, // a function literal
		"-": func(a, b int) int { return a - b },
		"*": mul,
	}
	for _, sym := range []string{"+", "-", "*"} {
		fmt.Println("5", sym, "3 =", ops[sym](5, 3))
	}
}
