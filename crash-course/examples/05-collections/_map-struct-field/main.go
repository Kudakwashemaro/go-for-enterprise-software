// EXPECT-COMPILE-ERROR: a map element is not addressable, so a field
// of a struct stored in a map cannot be assigned directly.
package main

import "fmt"

type Point struct{ X, Y int }

func main() {
	where := map[string]Point{"home": {1, 2}}
	where["home"].X = 10
	fmt.Println(where)
}
