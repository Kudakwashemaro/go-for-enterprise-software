// fallthrough runs the next clause's statements without testing its case.
package main

import "fmt"

func main() {
	for level := 3; level >= 0; level-- {
		fmt.Print("level ", level, ": ")
		switch level {
		case 3:
			fmt.Print("admin ")
			fallthrough
		case 2:
			fmt.Print("edit ")
			fallthrough
		case 1:
			fmt.Print("read")
		}
		fmt.Println()
	}
}
