// A channel operation orders memory: what was written before the close
// is visible after the receive that sees the close.
package main

import "fmt"

var message string // shared, with no lock

func main() {
	done := make(chan struct{})

	go func() {
		message = "hello from the goroutine" // (1) write
		close(done)                          // (2) then close
	}()

	<-done               // (3) returns because of (2), so (2) happens before (3)
	fmt.Println(message) // (4) guaranteed to see the write (1)
}
