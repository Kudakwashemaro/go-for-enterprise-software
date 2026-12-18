// Integer overflow at run time wraps around silently; it never panics.
package main

import (
	"fmt"
	"math"
)

func main() {
	var small int8 = 127
	small++
	fmt.Println(small) // -128

	var level uint8 = 0
	level--
	fmt.Println(level) // 255

	big := math.MaxInt64
	big++
	fmt.Println(big, big == math.MinInt64)

	var x int32 = 1 << 30
	fmt.Println(x * 4) // the result needs 33 bits: only zeros remain
}
