// Inside a switch, break leaves the switch, not the loop around it.
package main

import "fmt"

func main() {
	count := 0
Loop:
	for _, cmd := range []string{"add", "skip", "add", "quit", "add"} {
		switch cmd {
		case "add":
			count++
		case "skip":
			continue // continue always refers to a loop
		case "quit":
			break Loop // a plain break would only leave the switch
		}
		fmt.Println("after", cmd, "count =", count)
	}
	fmt.Println("final count:", count)
}
