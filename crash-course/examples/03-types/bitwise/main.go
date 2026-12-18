// Bitwise operators and shifts, shown in binary.
package main

import "fmt"

func main() {
	a, b := 0b1100, 0b1010
	fmt.Printf("a    %04b\nb    %04b\n", a, b)
	fmt.Printf("a&b  %04b  AND\n", a&b)
	fmt.Printf("a|b  %04b  OR\n", a|b)
	fmt.Printf("a^b  %04b  XOR\n", a^b)
	fmt.Printf("a&^b %04b  AND NOT: clear in a the bits set in b\n", a&^b)

	var u uint8 = 0b0000_1111
	fmt.Printf("^u   %08b  unary ^ flips every bit\n", ^u)

	n := 5
	fmt.Println(n<<3, 1000>>3) // x << k is x * 2^k; x >> k divides by 2^k
	neg, high := -16, uint8(0xF0)
	fmt.Println(neg>>2, high>>4) // signed: keeps the sign; unsigned: fills with 0
}
