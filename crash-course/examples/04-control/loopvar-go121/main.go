//go:build go1.21

// The build line above sets this file's language version to Go 1.21, from
// before per-iteration loop variables. All closures share one i.
package main

import "fmt"

func main() {
	var prints []func()
	for i := 0; i < 3; i++ {
		prints = append(prints, func() { fmt.Print(i, " ") })
	}
	for _, p := range prints {
		p()
	}
	fmt.Println()
}
