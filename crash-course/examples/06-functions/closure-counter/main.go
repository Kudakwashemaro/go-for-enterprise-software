// A closure is a function literal that uses variables from the
// function around it. It shares those variables, it does not copy them.
package main

import "fmt"

// counter returns a function that counts its own calls.
func counter() func() int {
	n := 0
	return func() int {
		n++ // n outlives the call of counter that created it
		return n
	}
}

func main() {
	a, b := counter(), counter() // two closures, two separate n's
	fmt.Println(a(), a(), a())
	fmt.Println(b())

	x := 1
	show := func() { fmt.Println("show sees x =", x) }
	x = 2
	show() // reads x now, not when show was created

	inc := func() { x++ } // writes go through to the outer x too
	inc()
	inc()
	fmt.Println("x =", x)
}
