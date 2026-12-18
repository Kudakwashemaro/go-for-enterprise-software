// os.Exit ends the program at once: deferred calls do not run.
package main

import (
	"fmt"
	"os"
)

func main() {
	defer fmt.Println("deferred: you will not see this")
	fmt.Println("about to call os.Exit(3)")
	os.Exit(3)
}
