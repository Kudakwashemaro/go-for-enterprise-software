// EXPECT-COMPILE-ERROR: the strings package is imported but never used.
package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println("strings is imported, but nothing here uses it")
}
