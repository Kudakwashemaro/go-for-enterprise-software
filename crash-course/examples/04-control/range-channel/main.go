// Ranging over a channel receives values until it is closed (Section 10).
package main

import "fmt"

func main() {
	ch := make(chan string, 3) // a buffered channel with room for 3 values
	ch <- "first"
	ch <- "second"
	ch <- "third"
	close(ch) // without close, the loop below would wait forever

	for msg := range ch {
		fmt.Println("got", msg)
	}
}
