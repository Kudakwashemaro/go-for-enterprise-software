// iota is the index of the line (ConstSpec) within a const declaration.
package main

import "fmt"

const (
	c0 = iota // 0
	c1 = iota // 1
	c2 = iota // 2
)

// An omitted expression repeats the previous one, so iota keeps counting.
const (
	a = iota // 0
	b        // 1, same as b = iota
	c        // 2
)

// Every const declaration starts again at 0.
const x = iota
const y = iota

// Within one line, every use of iota has the same value.
const (
	bit0, mask0 = 1 << iota, 1<<iota - 1 // iota == 0
	bit1, mask1                          // iota == 1
	_, _                                 // iota == 2, both values thrown away
	bit3, mask3                          // iota == 3
)

func main() {
	fmt.Println(c0, c1, c2)
	fmt.Println(a, b, c)
	fmt.Println(x, y)
	fmt.Println(bit0, mask0, bit1, mask1, bit3, mask3)
}
