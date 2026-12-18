// Integer literals in four bases, with optional underscores between digits.
package main

import "fmt"

func main() {
	fmt.Println(42, 4_2, 1_000_000)          // decimal
	fmt.Println(0b1010, 0b_1111_0000)        // binary: 0b
	fmt.Println(0o600, 0600)                 // octal: 0o, or just a leading 0
	fmt.Println(0xBadFace, 0xBad_Face, 0xff) // hexadecimal: 0x
	fmt.Println(0600 == 600, 0600 == 384)    // the leading-zero trap

	// Printf can show one value in each base.
	fmt.Printf("%d %b %o %O %x %X %#x\n", 255, 255, 255, 255, 255, 255, 255)
}
