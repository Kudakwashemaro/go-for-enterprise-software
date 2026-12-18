// A nil slice and an empty slice both have length 0, but only one is nil.
package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	var a []int  // nil: no backing array
	b := []int{} // empty, not nil
	fmt.Println(a == nil, b == nil, len(a), len(b))
	fmt.Printf("%v %v | %#v %#v\n", a, b, a, b)

	// Both work with len, range and append.
	for range a {
		fmt.Println("never runs")
	}
	a = append(a, 1)
	fmt.Println(a, a == nil)

	// The difference shows in some encodings: null versus [].
	var none []string
	ja, _ := json.Marshal(none)
	jb, _ := json.Marshal([]string{})
	fmt.Println(string(ja), string(jb))
}
