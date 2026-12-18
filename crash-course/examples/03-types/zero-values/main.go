// A variable declared without a value holds its type's zero value.
package main

import "fmt"

func main() {
	var b bool
	var i int
	var u8 uint8
	var f float64
	var c complex128
	var s string
	var r rune
	fmt.Printf("bool=%v int=%v uint8=%v float64=%v complex128=%v string=%q rune=%v\n",
		b, i, u8, f, c, s, r)

	// Types whose values refer to other data have the zero value nil.
	var p *int
	var list []int
	var ages map[string]int
	var err error
	fmt.Println(p, list, ages, err)
	fmt.Println(p == nil, list == nil, ages == nil, err == nil)
}
