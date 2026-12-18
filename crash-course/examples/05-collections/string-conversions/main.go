// Strings are immutable bytes; []byte and []rune are mutable copies.
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "café"
	fmt.Println(len(s), "bytes,", utf8.RuneCountInString(s), "runes")

	b := []byte(s) // the UTF-8 bytes, copied
	r := []rune(s) // the code points, decoded and copied
	fmt.Println(b, r)

	b[0] = 'C'
	r[3] = 'e'
	fmt.Println(string(b), string(r), s) // s itself is unchanged

	fmt.Println(s[:3], s[3:], string(r[3:])) // slicing a string cuts bytes
	fmt.Printf("%q\n", s[:4])                // cuts é in half: invalid UTF-8

	fmt.Println(string(rune(65)), string(r[3])) // a rune converts to its UTF-8 text
}
