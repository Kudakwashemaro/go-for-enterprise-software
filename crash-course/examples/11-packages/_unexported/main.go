// EXPECT-COMPILE-ERROR: names that start with a lower-case letter
// are not visible outside their package.
package main

import (
	"fmt"

	"gocrash/examples/11-packages/geometry"
)

func main() {
	r := geometry.Rect{W: 1, H: 2, label: "box"} // unexported field
	fmt.Println(r.label)                         // unexported field
	fmt.Println(geometry.scale(r, 2))            // unexported function
}
