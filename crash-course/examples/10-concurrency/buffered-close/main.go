// A buffered channel holds up to cap values. After close, the buffered
// values still arrive; then every receive returns the zero value at once.
package main

import "fmt"

func main() {
	ch := make(chan int, 3) // buffer of 3
	ch <- 7                 // no receiver needed: there is room
	ch <- 8
	fmt.Println("len:", len(ch), "cap:", cap(ch))

	close(ch) // no more sends; the values already buffered stay
	for range 3 {
		v, ok := <-ch // ok is false once the channel is closed AND empty
		fmt.Printf("v=%d ok=%t\n", v, ok)
	}
	fmt.Println(<-ch, <-ch) // never blocks: zero values forever

	var nilCh chan int // the zero value of a channel type is nil
	fmt.Println("nil channel:", nilCh == nil, len(nilCh), cap(nilCh))
}
