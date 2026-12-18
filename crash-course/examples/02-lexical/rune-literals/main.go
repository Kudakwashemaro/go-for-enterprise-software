// Rune literals are integers: the Unicode code point of one character.
package main

import "fmt"

func main() {
	runes := []rune{'a', 'ä', '本', '\t', '\'', '\x41', '\101', '\u00e9', '\u266b'}
	for _, r := range runes {
		fmt.Printf("%U %6d  %q\n", r, r, r)
	}
	fmt.Println('a'+1, string('a'+1)) // arithmetic works: runes are numbers
	fmt.Printf("%T\n", 'a')           // the default type rune is int32
}
