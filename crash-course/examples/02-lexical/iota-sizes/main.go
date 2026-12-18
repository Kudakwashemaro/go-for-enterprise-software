// Powers of 1024 from iota; the biggest only exist as untyped constants.
package main

import "fmt"

const (
	_  = iota             // skip 0
	KB = 1 << (10 * iota) // 1 << 10
	MB                    // 1 << 20
	GB                    // 1 << 30
	TB
	PB
	EB // 1 << 60: still fits in an int64
	ZB // 1 << 70: too big for any integer type
	YB // 1 << 80
)

func main() {
	fmt.Println(KB, MB, GB)
	fmt.Println(TB, PB, EB)
	fmt.Println(YB / ZB)   // constant arithmetic: the result 1024 fits in an int
	fmt.Println(YB / 1e24) // ratio of binary to decimal yottabyte, as a float64
	fmt.Printf("%.4g\n", float64(ZB))
}
