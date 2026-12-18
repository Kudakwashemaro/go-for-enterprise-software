// EXPECT-COMPILE-ERROR: an internal package can be imported only by code
// in the directory tree that contains the internal directory.
package main

import (
	"fmt"

	"gocrash/examples/11-packages/geometry/internal/mathx"
)

func main() {
	fmt.Println(mathx.Round2(3.14159))
}
