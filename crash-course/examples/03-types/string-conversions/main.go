// Numbers to text and back: conversions versus the strconv package.
package main

import (
	"fmt"
	"strconv"
)

func main() {
	n := 65
	fmt.Println(string(rune(n))) // the character with code point 65: "A"
	fmt.Println(strconv.Itoa(n)) // the decimal digits: "65"
	fmt.Println(fmt.Sprint(n) + "%")
	fmt.Println(strconv.FormatInt(255, 2), strconv.FormatInt(255, 16))

	fmt.Println(string([]byte{72, 105}), []byte("Hi")) // bytes <-> string
	fmt.Println(string([]rune{0x767d, 0x9d6c}), []rune("白鵬"))
	fmt.Printf("%q\n", string(rune(-1))) // not a code point: U+FFFD
}
