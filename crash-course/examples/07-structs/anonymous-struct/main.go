// Anonymous structs: a struct type literal used without a type name.
package main

import (
	"fmt"
	"strings"
)

type Point struct{ X, Y int }

func main() {
	// The usual use: a table of test cases, one struct per row.
	cases := []struct {
		in, want string
	}{
		{"go", "GO"},
		{"Spec", "SPEC"},
	}
	for _, tc := range cases {
		fmt.Println(tc.in, strings.ToUpper(tc.in) == tc.want)
	}

	// Identical underlying types: the anonymous value is assignable to Point.
	var p Point = struct{ X, Y int }{5, 6}
	fmt.Println(p)
}
