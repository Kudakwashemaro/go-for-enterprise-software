// Ranging over a string decodes UTF-8: the index is a byte offset
// and the value is a rune.
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "héllo, 世界"
	fmt.Println(len(s), "bytes,", utf8.RuneCountInString(s), "runes")

	for i, r := range s {
		fmt.Printf("%d:%q ", i, r)
	}
	fmt.Println()

	// Indexing a string gives bytes, not characters: é is two bytes.
	fmt.Println(s[1], s[2], s[1:3])

	// An invalid byte decodes as U+FFFD and the loop moves on one byte.
	for i, r := range "a\xffb" {
		fmt.Printf("%d:%U ", i, r)
	}
	fmt.Println()
}
