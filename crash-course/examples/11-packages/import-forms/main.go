// The import forms: plain, renamed and dot.
package main

import (
	"fmt"          // plain: the local name is the package's own name, fmt
	. "math"       // dot: Sqrt and Pi with no qualifier (rarely a good idea)
	"math/rand/v2" // the path ends in v2, but the package clause says rand
	str "strings"  // renamed: the local name is str
)

func main() {
	fmt.Println(str.ToUpper("renamed import"))
	fmt.Println(Sqrt(2), Pi)
	fmt.Println(rand.N(10) < 10) // a random int in [0, 10)
}
