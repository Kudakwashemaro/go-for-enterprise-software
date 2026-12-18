// The classic first deadlock: send and receive on an unbuffered channel
// in the same goroutine. The send waits for a receiver that never comes.
package main

import "fmt"

func main() {
	ch := make(chan int)
	ch <- 1 // blocks forever: nobody else can receive
	fmt.Println(<-ch)
}
