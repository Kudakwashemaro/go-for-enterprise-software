// Go source is UTF-8 text, so identifiers and strings may use any Unicode letter.
package main

import "fmt"

func main() {
	π := 3.14159 // Greek pi is a letter, so it is a valid identifier
	radius := 2.0
	área := π * radius * radius
	fmt.Println("area:", área)

	// Upper and lower case letters are different characters.
	name, Name := "lower-case name", "upper-case Name"
	fmt.Println(name, "/", Name)

	// String literals hold any text; it is stored as UTF-8 bytes.
	fmt.Println("Mhoro! Sawubona! Grüße! Γειά! 你好!")
}
