// A string is a read-only sequence of bytes, usually UTF-8 text.
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "héllo, 世界"
	fmt.Println(len(s), "bytes,", utf8.RuneCountInString(s), "runes")

	// Indexing gives a byte (uint8). 'é' takes two bytes, s[1] and s[2].
	fmt.Println(s[0], s[1], s[2])
	fmt.Printf("%c %T | %q\n", s[0], s[0], s[1:3])

	// range decodes UTF-8: i is the byte offset, r is a rune (int32).
	for i, r := range s {
		fmt.Printf("%d:%c ", i, r)
	}
	fmt.Println()

	var b byte = 'A' // byte is an alias for uint8
	var r rune = '界' // rune is an alias for int32
	fmt.Printf("%v %T | %v %T\n", b, b, r, r)
	fmt.Println([]byte("hé"), []rune("hé"))
}
