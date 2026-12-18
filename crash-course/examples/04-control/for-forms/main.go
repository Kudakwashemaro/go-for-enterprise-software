// Go has one loop keyword, for, in three forms (plus range).
package main

import "fmt"

func main() {
	for i := 0; i < 3; i++ { // 1. for clause: init; condition; post
		fmt.Print(i, " ")
	}
	fmt.Println("(for clause)")

	n := 1
	for n < 100 { // 2. condition only: Go's while loop
		n *= 3
	}
	fmt.Println(n, "(condition only)")

	tries := 0
	for { // 3. no condition: runs until break or return
		tries++
		if tries == 4 {
			break
		}
	}
	fmt.Println(tries, "(no condition, stopped by break)")

	for i := range 3 { // range over an integer (Go 1.22): 0, 1, 2
		fmt.Print(i, " ")
	}
	for range 2 { // no variable: just repeat
		fmt.Print("hip ")
	}
	var small uint8 = 2
	for i := range small { // i has the type of small
		fmt.Printf("%v:%T ", i, i)
	}
	for i := range -1 { // n <= 0: no iterations
		fmt.Print("never", i)
	}
	fmt.Println()
}
