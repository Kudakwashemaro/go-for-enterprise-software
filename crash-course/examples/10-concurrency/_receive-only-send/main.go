// EXPECT-COMPILE-ERROR: a receive-only channel cannot be sent on or closed.
package main

func drain(in <-chan int) {
	in <- 1   // not allowed: in is receive-only
	close(in) // not allowed either: closing is for the sending side
}

func main() {
	drain(make(chan int))
}
