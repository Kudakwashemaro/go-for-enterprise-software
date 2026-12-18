// select waits for whichever case is ready first: here, an answer or a timeout.
package main

import (
	"fmt"
	"time"
)

// fetch pretends to call a slow service that answers after d.
func fetch(d time.Duration) <-chan string {
	ch := make(chan string, 1) // room for the answer even if nobody waits for it
	go func() {
		time.Sleep(d)
		ch <- fmt.Sprint("answer after ", d)
	}()
	return ch
}

func main() {
	for _, d := range []time.Duration{20 * time.Millisecond, 300 * time.Millisecond} {
		select {
		case answer := <-fetch(d):
			fmt.Println(answer)
		case <-time.After(100 * time.Millisecond):
			fmt.Println("timed out after 100ms")
		}
	}
}
