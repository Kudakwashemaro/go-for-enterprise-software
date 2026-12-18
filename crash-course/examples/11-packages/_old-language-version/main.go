//go:build go1.21

// EXPECT-COMPILE-ERROR: the build line above sets this file's language
// version to Go 1.21, and range over an integer needs Go 1.22.
package main

import "fmt"

func main() {
	for i := range 3 {
		fmt.Println(i)
	}
}
