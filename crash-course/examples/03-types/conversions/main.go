// Explicit conversions between numeric types, and what they do to the value.
package main

import "fmt"

func main() {
	count, price := 3, 1.5
	fmt.Println(price*float64(count), int(price)*count) // 4.5 3

	x := 2.99
	fmt.Println(int(x), int(-x)) // float to int drops the fraction: toward zero

	big, neg := 300, -1
	fmt.Println(int8(big), uint8(big)) // only the low 8 bits survive: 44
	fmt.Println(uint8(neg), uint32(neg))

	v := uint16(0x10F0)
	fmt.Printf("%#x\n", uint32(int8(v))) // the spec's example: sign extension

	n := int64(1<<53 + 1) // float64 has 53 bits of precision
	fmt.Println(n, int64(float64(n)))
}
