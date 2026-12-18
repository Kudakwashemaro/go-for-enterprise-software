// The sizes of int and uint depend on the machine; the others are fixed.
package main

import (
	"fmt"
	"math"
	"runtime"
	"strconv"
)

func main() {
	fmt.Println("int has", strconv.IntSize, "bits on", runtime.GOARCH)
	fmt.Println("int range:", math.MinInt, "to", math.MaxInt)
	fmt.Println("float64 max:", math.MaxFloat64)
	fmt.Println("float32 keeps about 7 digits:", float32(1.23456789), "vs", 1.23456789)
}
