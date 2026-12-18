// Bit flags: each constant gets its own bit, so flags combine with |.
package main

import "fmt"

type Permission uint8 // a new type (Section 3) for the flags

const (
	Read    Permission = 1 << iota // 1 << 0 == 0b001
	Write                          // 1 << 1 == 0b010
	Execute                        // 1 << 2 == 0b100
)

func main() {
	p := Read | Write // set two bits
	fmt.Printf("%03b write=%t execute=%t\n", p, p&Write != 0, p&Execute != 0)

	p |= Execute // add a flag
	fmt.Printf("%03b\n", p)

	p &^= Write // clear a flag: AND NOT
	fmt.Printf("%03b write=%t\n", p, p&Write != 0)
}
