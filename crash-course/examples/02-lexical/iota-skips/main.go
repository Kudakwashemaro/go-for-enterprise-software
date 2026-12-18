// Skipping values, starting at 1, and building iota into expressions.
package main

import "fmt"

// Throw away 0 so that the zero value never means a real medal.
const (
	_ = iota
	Gold
	Silver
	Bronze
)

// The whole expression is repeated, each time with the next iota.
const (
	Low    = iota * 10 // 0
	Medium             // 10
	High               // 20
)

// iota counts lines even where it is not used.
const (
	A = iota // 0
	B = 100  // iota is 1 here, unused
	C        // repeats "100", so C is 100 too
	D = iota // 3
)

func main() {
	fmt.Println(Gold, Silver, Bronze)
	fmt.Println(Low, Medium, High)
	fmt.Println(A, B, C, D)
}
