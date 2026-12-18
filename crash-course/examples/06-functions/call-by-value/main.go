// Every argument is copied into its parameter. What the copy shares
// with the original depends on the type.
package main

import "fmt"

func setInt(n int)            { n = 99 }
func setArray(a [3]int)       { a[0] = 99 } // the whole array is copied
func setSlice(s []int)        { s[0] = 99 } // the header is copied, the array shared
func setMap(m map[string]int) { m["new"] = 1 }

func grow(s []int) {
	s = append(s, 4) // changes the local copy of the header only
	fmt.Println("  inside grow:", s)
}

func main() {
	n, arr, sl, m := 1, [3]int{1, 2, 3}, []int{1, 2, 3}, map[string]int{}
	setInt(n)
	setArray(arr)
	setSlice(sl)
	setMap(m)
	fmt.Println(n, arr, sl, m)

	grow(sl) // the caller's header still has length 3
	fmt.Println("after grow:", sl, len(sl))
}
