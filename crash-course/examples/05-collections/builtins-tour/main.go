// min, max and clear (Go 1.21), next to len and cap.
package main

import "fmt"

func main() {
	fmt.Println(min(3, 1, 2), max(2.5, 1), max("go", "gopher", "Go"))
	x, limit := 120, 100
	fmt.Println(min(x, limit)) // clamp to a limit

	s := []int{1, 2, 3}
	clear(s) // sets every element to its zero value; len stays 3
	fmt.Println(s, len(s), cap(s))

	m := map[string]bool{"a": true, "b": false}
	clear(m) // deletes every entry
	fmt.Println(m, len(m))

	const greeting = "hello"
	var arr [4]int
	fmt.Println(len(greeting), len(arr), cap(arr)) // constants here
}
