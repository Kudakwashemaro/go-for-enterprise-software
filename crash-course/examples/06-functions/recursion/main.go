// A function may call itself. A recursive function literal must be
// declared before it is assigned, so that it can refer to itself.
package main

import "fmt"

func factorial(n int) int {
	if n <= 1 { // base case
		return 1
	}
	return n * factorial(n-1)
}

func gcd(a, b int) int { // Euclid's algorithm
	if b == 0 {
		return a
	}
	return gcd(b, a%b)
}

func main() {
	fmt.Println(factorial(5), factorial(20))
	fmt.Println(gcd(84, 36))

	var fib func(int) int   // declared first...
	fib = func(n int) int { // ...so the literal can call fib
		if n < 2 {
			return n
		}
		return fib(n-1) + fib(n-2)
	}
	for i := range 10 {
		fmt.Print(fib(i), " ")
	}
	fmt.Println()
}
