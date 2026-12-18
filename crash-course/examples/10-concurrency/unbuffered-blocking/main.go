// On an unbuffered channel, a send waits until a receiver takes the value.
package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan int) // unbuffered: capacity 0
	waited := make(chan time.Duration)

	go func() {
		start := time.Now()
		ch <- 42 // blocks here until main receives
		waited <- time.Since(start)
	}()

	time.Sleep(100 * time.Millisecond) // the receiver is late on purpose
	fmt.Println("main received", <-ch)

	d := <-waited
	fmt.Println("the sender was blocked for at least 100ms:", d >= 100*time.Millisecond)
}
