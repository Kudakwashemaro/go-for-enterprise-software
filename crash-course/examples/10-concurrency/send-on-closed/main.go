// Sending on a closed channel is a run-time panic.
package main

import "fmt"

func main() {
	ch := make(chan int, 1)
	close(ch)
	fmt.Println("closed the channel, now sending...")
	ch <- 1 // panic: send on closed channel
}
