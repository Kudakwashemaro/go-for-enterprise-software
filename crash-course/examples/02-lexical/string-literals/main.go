// Interpreted "..." strings process escapes; raw `...` strings do not.
package main

import "fmt"

func main() {
	path := "C:\\Users\\tariro" // \\ is one backslash
	raw := `C:\Users\tariro`    // in a raw string a backslash is just a backslash
	fmt.Println(path, path == raw)

	poem := `A raw string
can span lines.`
	fmt.Println(poem)
	fmt.Println("tab:\t| quote:\" | newline:\nnext line")

	// The spec's example: five spellings of the same three characters.
	a := "日本語"
	b := `日本語`
	c := "\u65e5\u672c\u8a9e"
	d := "\U000065e5\U0000672c\U00008a9e"
	e := "\xe6\x97\xa5\xe6\x9c\xac\xe8\xaa\x9e"
	fmt.Println(a == b, b == c, c == d, d == e, "length:", len(a))

	// \xff is one byte; \u00FF is the character ÿ, two bytes in UTF-8.
	fmt.Println(len("\xff"), len("\u00FF"), len("ÿ"))
}
