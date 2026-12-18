// os.Args holds the program's name followed by its command-line arguments.
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	fmt.Println("program:", filepath.Base(os.Args[0]))
	fmt.Println("arguments:", len(os.Args)-1)

	for i, arg := range os.Args[1:] { // skip os.Args[0], the program itself
		fmt.Printf("  os.Args[%d] = %q\n", i+1, arg)
	}
}
