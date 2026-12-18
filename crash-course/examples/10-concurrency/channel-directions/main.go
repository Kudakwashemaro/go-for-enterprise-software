// Directional channel types say who may send and who may receive.
package main

import "fmt"

// produce may only send on out. It closes out when it has finished.
func produce(out chan<- string) {
	defer close(out) // the sender closes, never the receiver
	for _, w := range []string{"send", "receive", "close"} {
		out <- w
	}
}

// consume may only receive from in.
func consume(in <-chan string) {
	for w := range in { // receives until the channel is closed and empty
		fmt.Println("got", w)
	}
	fmt.Println("channel closed, loop over")
}

func main() {
	ch := make(chan string) // bidirectional
	go produce(ch)          // chan string is assignable to chan<- string
	consume(ch)             // ... and to <-chan string
}
