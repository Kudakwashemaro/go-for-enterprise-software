// An index out of range is a run-time panic.
package main

import "fmt"

func total(marks []int) int {
	sum := 0
	for i := 0; i <= len(marks); i++ { // BUG: <= runs one step too far
		sum += marks[i]
	}
	return sum
}

func main() {
	marks := []int{70, 80, 90}
	fmt.Println("total:", total(marks))
}
