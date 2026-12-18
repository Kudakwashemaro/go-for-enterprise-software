// Run this first. If it prints "Setup OK", Go is working on your machine.
package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("Go version:", runtime.Version())
	fmt.Println("Running on:", runtime.GOOS+"/"+runtime.GOARCH, "with", runtime.NumCPU(), "CPUs")
	fmt.Println("Setup OK")
}
