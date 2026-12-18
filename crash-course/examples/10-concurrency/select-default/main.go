// A default case makes select non-blocking: it runs when no case is ready.
package main

import "fmt"

func main() {
	ch := make(chan int, 1)
	for i := range 3 {
		select {
		case ch <- i: // only possible while the buffer has room
			fmt.Println("sent", i)
		default:
			fmt.Println("buffer full, dropped", i)
		}
	}
	select {
	case v := <-ch:
		fmt.Println("received", v)
	default:
		fmt.Println("nothing to receive")
	}
}
